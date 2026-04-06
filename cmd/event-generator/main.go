package main

import (
	"context"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"pulse/internal/config"
	"pulse/internal/handler"
	"pulse/internal/middleware"
	"pulse/internal/service"
	"syscall"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

func main() {
	godotenv.Load()
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load config", "error", err)
		os.Exit(1)
	}

	var logLevel slog.Level
	if err := logLevel.UnmarshalText([]byte(cfg.LogLevel)); err != nil {
		logLevel = slog.LevelInfo
	}
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: logLevel}))
	logger.Info("event-generator starting")

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	client := &http.Client{Timeout: 5 * time.Second}
	url := cfg.IngestionApiUrl + "/events"

	egService := service.NewEventGeneratorService(logger, client, url, false)
	egHandler := handler.NewEventGeneratorHandler(egService)

	go egService.GenerateAndSend(ctx)

	router := gin.New()
	router.Use(gin.Recovery())
	router.Use(middleware.Logger(logger))
	router.POST("/generator/start", egHandler.Start)
	router.POST("/generator/stop", egHandler.Stop)

	server := &http.Server{
		Addr:    ":" + cfg.EventGeneratorApiHTTPPort,
		Handler: router,
	}
	go server.ListenAndServe()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Info("shutting down")
	cancel()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()
	server.Shutdown(shutdownCtx)
}
