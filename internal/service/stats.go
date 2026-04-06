package service

import (
	"context"
	"fmt"
	"log/slog"
	"pulse/internal/domain"
	"pulse/internal/repository"
	"pulse/internal/telemetry"
	"time"

	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type StatsService struct {
	logger            *slog.Logger
	pgStatsRepository repository.StatsRepository
	chEventRepository repository.EventRepository
	tracer            trace.Tracer
	metrics           *telemetry.ProcessingMetrics
}

func NewStatsService(logger *slog.Logger, pgsr repository.StatsRepository, cher repository.EventRepository, tracer trace.Tracer, metrics *telemetry.ProcessingMetrics) *StatsService {
	return &StatsService{logger: logger, pgStatsRepository: pgsr, chEventRepository: cher, tracer: tracer, metrics: metrics}
}

func (ss *StatsService) Process(ctx context.Context, event domain.Event) error {
	ctx, span := ss.tracer.Start(ctx, "StatsService.Process")
	defer span.End()

	span.SetAttributes(
		attribute.String("event.source", event.Source),
		attribute.String("event.type", string(event.Type)),
	)

	stats := domain.SourceStats{
		Source:         event.Source,
		WindowStart:    event.Timestamp.Truncate(time.Minute),
		TotalEvents:    1,
		ErrorCount:     0,
		AverageLatency: event.Latency(),
	}

	if event.Type == domain.EventTypeError {
		stats.ErrorCount = 1
	}

	if err := ss.pgStatsRepository.Upsert(ctx, stats); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		ss.metrics.ProcessingErrors.Add(ctx, 1)
		return fmt.Errorf("processing event: %w", err)
	}

	if err := ss.chEventRepository.Save(ctx, event); err != nil {
		ss.logger.Error("failed to upsert data to CH", "error", err)
	}

	ss.metrics.EventsProcessed.Add(ctx, 1)
	ss.logger.Info("stats updated", "source", event.Source, "window", stats.WindowStart)

	return nil
}

func (ss *StatsService) GetBySource(ctx context.Context, source string, from, to time.Time) ([]domain.SourceStats, error) {
	stats, err := ss.pgStatsRepository.GetBySource(ctx, source, from, to)
	if err != nil {
		return nil, fmt.Errorf("get stats by source: %w", err)
	}
	return stats, nil
}

func (ss *StatsService) GetSummary(ctx context.Context) ([]domain.SourceStats, error) {
	stats, err := ss.pgStatsRepository.GetSummary(ctx)
	if err != nil {
		return nil, fmt.Errorf("get summary: %w", err)
	}
	return stats, nil
}
