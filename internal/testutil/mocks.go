package testutil

import (
	"context"
	"time"

	"pulse/internal/domain"
	"pulse/internal/messaging"
	"pulse/internal/telemetry"

	metricnoop "go.opentelemetry.io/otel/metric/noop"
	"go.opentelemetry.io/otel/trace"
	tracenoop "go.opentelemetry.io/otel/trace/noop"
)

type MockEventRepository struct {
	SaveFunc func(ctx context.Context, event domain.Event) error
}

func (m *MockEventRepository) Save(ctx context.Context, event domain.Event) error {
	if m.SaveFunc != nil {
		return m.SaveFunc(ctx, event)
	}
	return nil
}

type MockStatsRepository struct {
	UpsertFunc      func(ctx context.Context, stats domain.SourceStats) error
	GetBySourceFunc func(ctx context.Context, source string, from, to time.Time) ([]domain.SourceStats, error)
	GetSummaryFunc  func(ctx context.Context) ([]domain.SourceStats, error)
}

func (m *MockStatsRepository) Upsert(ctx context.Context, stats domain.SourceStats) error {
	if m.UpsertFunc != nil {
		return m.UpsertFunc(ctx, stats)
	}
	return nil
}

func (m *MockStatsRepository) GetBySource(ctx context.Context, source string, from, to time.Time) ([]domain.SourceStats, error) {
	if m.GetBySourceFunc != nil {
		return m.GetBySourceFunc(ctx, source, from, to)
	}
	return nil, nil
}

func (m *MockStatsRepository) GetSummary(ctx context.Context) ([]domain.SourceStats, error) {
	if m.GetSummaryFunc != nil {
		return m.GetSummaryFunc(ctx)
	}
	return nil, nil
}

type MockDeduplicator struct {
	IsDuplicateFunc func(ctx context.Context, eventID string) (bool, error)
}

func (m *MockDeduplicator) IsDuplicate(ctx context.Context, eventID string) (bool, error) {
	if m.IsDuplicateFunc != nil {
		return m.IsDuplicateFunc(ctx, eventID)
	}
	return false, nil
}

type MockEventProducer struct {
	PublishFunc func(ctx context.Context, event domain.Event) error
}

func (m *MockEventProducer) Publish(ctx context.Context, event domain.Event) error {
	if m.PublishFunc != nil {
		return m.PublishFunc(ctx, event)
	}
	return nil
}

type MockDLQProducer struct {
	PublishFunc func(ctx context.Context, msg messaging.DLQMessage) error
}

func (m *MockDLQProducer) Publish(ctx context.Context, msg messaging.DLQMessage) error {
	if m.PublishFunc != nil {
		return m.PublishFunc(ctx, msg)
	}
	return nil
}

func NoopTracer() trace.Tracer {
	return tracenoop.NewTracerProvider().Tracer("test")
}

func NoopIngestionMetrics() *telemetry.IngestionMetrics {
	m, _ := telemetry.NewIngestionMetrics(metricnoop.NewMeterProvider().Meter("test"))
	return m
}

func NoopProcessingMetrics() *telemetry.ProcessingMetrics {
	m, _ := telemetry.NewProcessingMetrics(metricnoop.NewMeterProvider().Meter("test"))
	return m
}
