package main

import (
	"context"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"pulse/internal/config"
	"pulse/internal/deduplicator"
	appgrpc "pulse/internal/grpc"
	"pulse/internal/handler"
	"pulse/internal/messaging"
	"pulse/internal/messaging/kafka"
	"pulse/internal/middleware"
	"pulse/internal/repository/postgres"
	"pulse/internal/repository/redis"
	"pulse/internal/service"
	"pulse/internal/telemetry"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/otel"
)

func main() {
	godotenv.Load()
	if err := run(); err != nil {
		slog.Error("fatal", "error", err)
		os.Exit(1)
	}
}

func run() error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	logger := newLogger(cfg.LogLevel)
	logger.Info("ingestion-api starting", "http-port", cfg.IngestionApiHTTPPort, "kafka-brokers", cfg.KafkaBrokers)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	tp, err := telemetry.InitTracer(ctx, cfg.ServiceName, cfg.OTLPEndpoint)
	if err != nil {
		return fmt.Errorf("init tracer: %w", err)
	}
	mp, err := telemetry.InitMetrics(ctx, cfg.ServiceName)
	if err != nil {
		return fmt.Errorf("init metrics: %w", err)
	}
	appMetrics, err := telemetry.NewIngestionMetrics(otel.Meter(cfg.ServiceName))
	if err != nil {
		return fmt.Errorf("init app metrics: %w", err)
	}

	db, err := postgres.NewPool(ctx, cfg.DBUrl)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer db.Close()

	redisClient, err := redis.NewClient(ctx, cfg.RedisAddress)
	if err != nil {
		return fmt.Errorf("connect to redis: %w", err)
	}
	defer redisClient.Close()

	if err := kafka.EnsureTopicsExist(ctx, cfg.KafkaBrokers, messaging.AllTopics()...); err != nil {
		return fmt.Errorf("ensure kafka topics: %w", err)
	}
	eventProducer, err := kafka.NewEventProducer(cfg.KafkaBrokers, messaging.TopicEvents, logger)
	if err != nil {
		return fmt.Errorf("create kafka producer: %w", err)
	}
	defer eventProducer.Close()

	dedup := deduplicator.NewRedisDeduplicator(redisClient)
	eventService := service.NewEventService(logger, postgres.NewEventRepository(db), dedup, eventProducer, otel.Tracer(cfg.ServiceName), appMetrics)

	queryClient, grpcConn, err := appgrpc.NewQueryServiceClient(cfg.QueryServiceGRPCUrl)
	if err != nil {
		return fmt.Errorf("connect to query-service: %w", err)
	}
	defer grpcConn.Close()

	healthHandler := handler.NewHealthHandler(map[string]func(context.Context) error{
		"postgres": db.Ping,
		"redis":    func(ctx context.Context) error { return redisClient.Ping(ctx).Err() },
	})

	router := buildRouter(cfg, logger,
		handler.NewEventHandler(eventService, logger),
		handler.NewStatsHandler(queryClient, cfg.GRPCTimeout, logger),
		healthHandler,
	)

	server := &http.Server{
		Addr:         ":" + cfg.IngestionApiHTTPPort,
		Handler:      otelhttp.NewHandler(router, "ingestion-api"),
		ReadTimeout:  cfg.HTTPReadTimeout,
		WriteTimeout: cfg.HTTPWriteTimeout,
		IdleTimeout:  cfg.HTTPIdleTimeout,
	}

	go server.ListenAndServe()
	logger.Info("ingestion-api ready")

	<-ctx.Done()
	logger.Info("shutting down")

	serverCtx, serverCancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer serverCancel()
	if err := server.Shutdown(serverCtx); err != nil {
		logger.Error("server shutdown error", "error", err)
	}

	telemetryCtx, telemetryCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer telemetryCancel()
	telemetry.Shutdown(telemetryCtx, tp, mp)

	return nil
}

func buildRouter(cfg config.Config, logger *slog.Logger, eventHandler *handler.EventHandler, statsHandler *handler.StatsHandler, healthHandler *handler.HealthHandler) *gin.Engine {
	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger(logger))

	router.GET("/metrics", gin.WrapH(promhttp.Handler()))
	router.GET("/healthz", gin.WrapF(healthHandler.Live))
	router.GET("/readyz", gin.WrapF(healthHandler.Ready))
	router.POST("/events", eventHandler.Create)

	stats := router.Group("/stats", middleware.Auth(cfg.JWTSecret))
	stats.GET("/summary", statsHandler.GetSummary)
	stats.GET("/source/:source", statsHandler.GetBySource)

	return router
}

func newLogger(level string) *slog.Logger {
	var logLevel slog.Level
	if err := logLevel.UnmarshalText([]byte(level)); err != nil {
		logLevel = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
}
