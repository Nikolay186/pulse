package service_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"
	"time"

	"pulse/internal/domain"
	"pulse/internal/service"
	"pulse/internal/testutil"
)

func newTestStatsService(
	statsRepo *testutil.MockStatsRepository,
	eventRepo *testutil.MockEventRepository,
) *service.StatsService {
	return service.NewStatsService(
		slog.Default(),
		statsRepo,
		eventRepo,
		testutil.NoopTracer(),
		testutil.NoopProcessingMetrics(),
	)
}

func TestStatsService_Process_HappyPath(t *testing.T) {
	var captured domain.SourceStats
	svc := newTestStatsService(
		&testutil.MockStatsRepository{
			UpsertFunc: func(_ context.Context, stats domain.SourceStats) error {
				captured = stats
				return nil
			},
		},
		&testutil.MockEventRepository{},
	)

	now := time.Now().UTC()
	err := svc.Process(context.Background(), domain.Event{
		Source:    "payment-service",
		Type:      domain.EventTypeRequest,
		Timestamp: now,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if captured.Source != "payment-service" {
		t.Errorf("expected source 'payment-service', got %q", captured.Source)
	}
	if captured.TotalEvents != 1 {
		t.Errorf("expected TotalEvents=1, got %d", captured.TotalEvents)
	}
	if captured.ErrorCount != 0 {
		t.Errorf("expected ErrorCount=0, got %d", captured.ErrorCount)
	}
	if captured.WindowStart != now.Truncate(time.Minute) {
		t.Errorf("expected WindowStart=%v, got %v", now.Truncate(time.Minute), captured.WindowStart)
	}
}

func TestStatsService_Process_ErrorEventIncreasesErrorCount(t *testing.T) {
	var captured domain.SourceStats
	svc := newTestStatsService(
		&testutil.MockStatsRepository{
			UpsertFunc: func(_ context.Context, stats domain.SourceStats) error {
				captured = stats
				return nil
			},
		},
		&testutil.MockEventRepository{},
	)

	err := svc.Process(context.Background(), domain.Event{
		Source:    "auth-service",
		Type:      domain.EventTypeError,
		Timestamp: time.Now().UTC(),
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if captured.ErrorCount != 1 {
		t.Errorf("expected ErrorCount=1 for error event, got %d", captured.ErrorCount)
	}
}

func TestStatsService_Process_NonErrorEventHasZeroErrorCount(t *testing.T) {
	var captured domain.SourceStats
	svc := newTestStatsService(
		&testutil.MockStatsRepository{
			UpsertFunc: func(_ context.Context, stats domain.SourceStats) error {
				captured = stats
				return nil
			},
		},
		&testutil.MockEventRepository{},
	)

	for _, et := range []domain.EventType{domain.EventTypeRequest, domain.EventTypeAuth, domain.EventTypePayment} {
		captured = domain.SourceStats{}
		svc.Process(context.Background(), domain.Event{
			Source:    "svc",
			Type:      et,
			Timestamp: time.Now().UTC(),
		})
		if captured.ErrorCount != 0 {
			t.Errorf("expected ErrorCount=0 for type %q, got %d", et, captured.ErrorCount)
		}
	}
}

func TestStatsService_Process_UpsertError(t *testing.T) {
	svc := newTestStatsService(
		&testutil.MockStatsRepository{
			UpsertFunc: func(_ context.Context, _ domain.SourceStats) error {
				return errors.New("database error")
			},
		},
		&testutil.MockEventRepository{},
	)

	err := svc.Process(context.Background(), domain.Event{
		Source:    "api-gateway",
		Type:      domain.EventTypeRequest,
		Timestamp: time.Now().UTC(),
	})

	if err == nil {
		t.Fatal("expected error from upsert failure, got nil")
	}
}

func TestStatsService_Process_ClickHouseErrorIsNonFatal(t *testing.T) {
	svc := newTestStatsService(
		&testutil.MockStatsRepository{},
		&testutil.MockEventRepository{
			SaveFunc: func(_ context.Context, _ domain.Event) error {
				return errors.New("clickhouse unavailable")
			},
		},
	)

	err := svc.Process(context.Background(), domain.Event{
		Source:    "api-gateway",
		Type:      domain.EventTypeRequest,
		Timestamp: time.Now().UTC(),
	})

	if err != nil {
		t.Errorf("clickhouse error should be non-fatal, got: %v", err)
	}
}

func TestStatsService_Process_LatencyFromPayload(t *testing.T) {
	var captured domain.SourceStats
	svc := newTestStatsService(
		&testutil.MockStatsRepository{
			UpsertFunc: func(_ context.Context, stats domain.SourceStats) error {
				captured = stats
				return nil
			},
		},
		&testutil.MockEventRepository{},
	)

	svc.Process(context.Background(), domain.Event{
		Source:    "svc",
		Type:      domain.EventTypeRequest,
		Timestamp: time.Now().UTC(),
		Payload:   map[string]any{"latency": 250},
	})

	if captured.AverageLatency == nil {
		t.Fatal("expected AverageLatency to be set")
	}
	if *captured.AverageLatency != 250.0 {
		t.Errorf("expected AverageLatency=250, got %v", *captured.AverageLatency)
	}
}
