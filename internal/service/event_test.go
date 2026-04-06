package service_test

import (
	"context"
	"errors"
	"log/slog"
	"testing"

	"pulse/internal/domain"
	"pulse/internal/service"
	"pulse/internal/testutil"
)

func newTestEventService(
	repo *testutil.MockEventRepository,
	dedup *testutil.MockDeduplicator,
	producer *testutil.MockEventProducer,
) *service.EventService {
	return service.NewEventService(
		slog.Default(),
		repo,
		dedup,
		producer,
		testutil.NoopTracer(),
		testutil.NoopIngestionMetrics(),
	)
}

func TestEventService_Create_HappyPath(t *testing.T) {
	svc := newTestEventService(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	event, err := svc.Create(context.Background(), domain.Event{
		Source: "test-service",
		Type:   domain.EventTypeRequest,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event.ID == "" {
		t.Error("expected ID to be assigned")
	}
	if event.Timestamp.IsZero() {
		t.Error("expected Timestamp to be set")
	}
}

func TestEventService_Create_PreservesProvidedID(t *testing.T) {
	svc := newTestEventService(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	event, err := svc.Create(context.Background(), domain.Event{
		ID:     "my-custom-id",
		Source: "test-service",
		Type:   domain.EventTypeRequest,
	})

	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if event.ID != "my-custom-id" {
		t.Errorf("expected ID to be preserved, got %q", event.ID)
	}
}

func TestEventService_Create_Duplicate(t *testing.T) {
	svc := newTestEventService(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{
			IsDuplicateFunc: func(_ context.Context, _ string) (bool, error) {
				return true, nil
			},
		},
		&testutil.MockEventProducer{},
	)

	_, err := svc.Create(context.Background(), domain.Event{
		Source: "test-service",
		Type:   domain.EventTypeRequest,
	})

	if !errors.Is(err, domain.ErrDuplicate) {
		t.Errorf("expected ErrDuplicate, got %v", err)
	}
}

func TestEventService_Create_DeduplicatorError(t *testing.T) {
	svc := newTestEventService(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{
			IsDuplicateFunc: func(_ context.Context, _ string) (bool, error) {
				return false, errors.New("redis unavailable")
			},
		},
		&testutil.MockEventProducer{},
	)

	_, err := svc.Create(context.Background(), domain.Event{
		Source: "test-service",
		Type:   domain.EventTypeRequest,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestEventService_Create_RepositoryError(t *testing.T) {
	svc := newTestEventService(
		&testutil.MockEventRepository{
			SaveFunc: func(_ context.Context, _ domain.Event) error {
				return errors.New("database unavailable")
			},
		},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{},
	)

	_, err := svc.Create(context.Background(), domain.Event{
		Source: "test-service",
		Type:   domain.EventTypeRequest,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestEventService_Create_ProducerError(t *testing.T) {
	svc := newTestEventService(
		&testutil.MockEventRepository{},
		&testutil.MockDeduplicator{},
		&testutil.MockEventProducer{
			PublishFunc: func(_ context.Context, _ domain.Event) error {
				return errors.New("kafka unavailable")
			},
		},
	)

	_, err := svc.Create(context.Background(), domain.Event{
		Source: "test-service",
		Type:   domain.EventTypeRequest,
	})

	if err == nil {
		t.Fatal("expected error, got nil")
	}
}
