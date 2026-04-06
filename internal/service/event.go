package service

import (
	"context"
	"fmt"
	"log/slog"
	"pulse/internal/deduplicator"
	"pulse/internal/domain"
	"pulse/internal/messaging"
	"pulse/internal/repository"
	"pulse/internal/telemetry"
	"time"

	"github.com/google/uuid"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

type EventService struct {
	logger            *slog.Logger
	eventRepository   repository.EventRepository
	eventDeduplicator deduplicator.Deduplicator
	eventProducer     messaging.EventProducer
	tracer            trace.Tracer
	metrics           *telemetry.IngestionMetrics
}

func NewEventService(logger *slog.Logger, er repository.EventRepository, ed deduplicator.Deduplicator, ep messaging.EventProducer, tracer trace.Tracer, metrics *telemetry.IngestionMetrics) *EventService {
	return &EventService{logger: logger, eventRepository: er, eventDeduplicator: ed, eventProducer: ep, tracer: tracer, metrics: metrics}
}

func (es *EventService) Create(ctx context.Context, event domain.Event) (domain.Event, error) {
	ctx, span := es.tracer.Start(ctx, "EventService.Create")
	defer span.End()

	if event.ID == "" {
		event.ID = uuid.New().String()
	}
	event.Timestamp = time.Now().UTC()

	span.SetAttributes(
		attribute.String("event.id", event.ID),
		attribute.String("event.source", event.Source),
		attribute.String("event.type", string(event.Type)),
	)

	isDuplicate, err := es.eventDeduplicator.IsDuplicate(ctx, event.ID)
	if err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return domain.Event{}, fmt.Errorf("checking duplicate event: %w", err)
	}

	if isDuplicate {
		es.metrics.EventsDuplicate.Add(ctx, 1)
		span.SetStatus(codes.Error, "duplicate event")
		return domain.Event{}, domain.ErrDuplicate
	}

	if err := es.eventRepository.Save(ctx, event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return domain.Event{}, fmt.Errorf("saving event: %w", err)
	}

	if err := es.eventProducer.Publish(ctx, event); err != nil {
		span.RecordError(err)
		span.SetStatus(codes.Error, err.Error())
		return domain.Event{}, fmt.Errorf("publishing event: %w", err)
	}

	es.metrics.EventsIngested.Add(ctx, 1)
	es.logger.Info("event created", "id", event.ID, "source", event.Source, "type", event.Type)

	return event, nil
}
