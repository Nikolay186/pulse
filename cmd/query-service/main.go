package main

import (
	"context"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"os"
	"os/signal"
	"pulse/internal/config"
	"pulse/internal/consumer"
	grpcHandler "pulse/internal/grpc"
	"pulse/internal/handler"
	"pulse/internal/messaging"
	"pulse/internal/messaging/kafka"
	"pulse/internal/repository/clickhouse"
	"pulse/internal/repository/postgres"
	"pulse/internal/service"
	"pulse/internal/telemetry"
	"pulse/pkg/proto"
	"sync"
	"syscall"
	"time"

	"github.com/joho/godotenv"
	"github.com/prometheus/client_golang/prometheus/promhttp"
	"go.opentelemetry.io/contrib/instrumentation/google.golang.org/grpc/otelgrpc"
	"go.opentelemetry.io/otel"
	"google.golang.org/grpc"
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
	logger.Info("query-service starting", "grpc-port", cfg.GRPCPort)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var wg sync.WaitGroup

	tp, err := telemetry.InitTracer(ctx, cfg.ServiceName, cfg.OTLPEndpoint)
	if err != nil {
		return fmt.Errorf("init tracer: %w", err)
	}
	mp, err := telemetry.InitMetrics(ctx, cfg.ServiceName)
	if err != nil {
		return fmt.Errorf("init metrics: %w", err)
	}
	appMetrics, err := telemetry.NewProcessingMetrics(otel.Meter(cfg.ServiceName))
	if err != nil {
		return fmt.Errorf("init app metrics: %w", err)
	}

	db, err := postgres.NewPool(ctx, cfg.DBUrl)
	if err != nil {
		return fmt.Errorf("connect to postgres: %w", err)
	}
	defer db.Close()

	chConn, err := clickhouse.NewConnection(ctx, cfg.ClickHouseHost, cfg.ClickHousePort, cfg.ClickHouseDB, cfg.ClickHouseUser, cfg.ClickHousePassword)
	if err != nil {
		return fmt.Errorf("connect to clickhouse: %w", err)
	}
	defer chConn.Close()

	if err := kafka.EnsureTopicsExist(ctx, cfg.KafkaBrokers, messaging.AllTopics()...); err != nil {
		return fmt.Errorf("ensure kafka topics: %w", err)
	}
	dlqProducer, err := kafka.NewDLQProducer(cfg.KafkaBrokers, messaging.TopicDLQ, logger)
	if err != nil {
		return fmt.Errorf("create dlq producer: %w", err)
	}
	defer dlqProducer.Close()

	chEventsRepository := clickhouse.NewBufferedEventRepository(ctx, chConn, logger, cfg.ClickHouseFlushTimeout, dlqProducer)
	statsService := service.NewStatsService(logger, postgres.NewStatsRepository(db), chEventsRepository, otel.Tracer(cfg.ServiceName), appMetrics)

	eventConsumer, err := consumer.NewEventConsumer(cfg.KafkaBrokers, "query-service", logger, statsService, dlqProducer)
	if err != nil {
		return fmt.Errorf("create event consumer: %w", err)
	}

	grpcServer, err := startGRPCServer(cfg.GRPCPort, statsService, logger)
	if err != nil {
		return fmt.Errorf("start grpc server: %w", err)
	}
	logger.Info("grpc server listening", "port", cfg.GRPCPort)

	healthHandler := handler.NewHealthHandler(map[string]func(context.Context) error{
		"postgres":   db.Ping,
		"clickhouse": chConn.Ping,
	})
	go startMetricsServer(cfg.MetricsPort, healthHandler, logger)

	wg.Add(1)
	go eventConsumer.Start(ctx, &wg)

	logger.Info("query-service ready")
	<-ctx.Done()
	logger.Info("shutting down")

	wg.Wait()
	chEventsRepository.Wait()
	grpcServer.GracefulStop()

	telemetryCtx, telemetryCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer telemetryCancel()
	telemetry.Shutdown(telemetryCtx, tp, mp)

	return nil
}

func startGRPCServer(port string, statsService *service.StatsService, logger *slog.Logger) (*grpc.Server, error) {
	listener, err := net.Listen("tcp", ":"+port)
	if err != nil {
		return nil, fmt.Errorf("listen on port %s: %w", port, err)
	}

	server := grpc.NewServer(
		grpc.StatsHandler(otelgrpc.NewServerHandler()),
	)
	proto.RegisterStatsServiceServer(server, grpcHandler.NewStatsServer(statsService))

	go func() {
		if err := server.Serve(listener); err != nil {
			logger.Error("grpc server error", "error", err)
		}
	}()

	return server, nil
}

func startMetricsServer(port string, health *handler.HealthHandler, logger *slog.Logger) {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	mux.HandleFunc("/healthz", health.Live)
	mux.HandleFunc("/readyz", health.Ready)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		logger.Error("metrics server error", "error", err)
	}
}

func newLogger(level string) *slog.Logger {
	var logLevel slog.Level
	if err := logLevel.UnmarshalText([]byte(level)); err != nil {
		logLevel = slog.LevelInfo
	}
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
}
