package telemetry

import "go.opentelemetry.io/otel/metric"

type IngestionMetrics struct {
	EventsIngested  metric.Int64Counter
	EventsDuplicate metric.Int64Counter
}

type ProcessingMetrics struct {
	EventsProcessed  metric.Int64Counter
	ProcessingErrors metric.Int64Counter
}

func NewIngestionMetrics(meter metric.Meter) (*IngestionMetrics, error) {
	ingested, err := meter.Int64Counter("events.ingested",
		metric.WithDescription("Total events received by ingestion-api"))
	if err != nil {
		return nil, err
	}

	duplicate, err := meter.Int64Counter("events.duplicate",
		metric.WithDescription("Duplicate events rejected"))
	if err != nil {
		return nil, err
	}

	return &IngestionMetrics{
		EventsIngested:  ingested,
		EventsDuplicate: duplicate,
	}, nil
}

func NewProcessingMetrics(meter metric.Meter) (*ProcessingMetrics, error) {
	processed, err := meter.Int64Counter("events.processed",
		metric.WithDescription("Events successfully processed by query-service"))
	if err != nil {
		return nil, err
	}

	processingErrors, err := meter.Int64Counter("events.processing_errors",
		metric.WithDescription("Events that failed to process in query-service"))
	if err != nil {
		return nil, err
	}

	return &ProcessingMetrics{
		EventsProcessed:  processed,
		ProcessingErrors: processingErrors,
	}, nil
}
