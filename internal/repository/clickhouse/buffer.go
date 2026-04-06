package clickhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"pulse/internal/domain"
	"pulse/internal/messaging"
	"sync"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

const (
	batchSize     = 1000
	flushInterval = 5 * time.Second
	maxRetries    = 3
	dlqTimeout    = 10 * time.Second
)

type BufferedEventRepository struct {
	connection   driver.Conn
	logger       *slog.Logger
	mutex        sync.Mutex
	buffer       []domain.Event
	wg           sync.WaitGroup
	flushTimeout time.Duration
	dlqProducer  messaging.DLQProducer
}

func NewBufferedEventRepository(ctx context.Context, connection driver.Conn, logger *slog.Logger, flushTimeout time.Duration, dlqProducer messaging.DLQProducer) *BufferedEventRepository {
	repository := &BufferedEventRepository{
		connection:   connection,
		logger:       logger,
		buffer:       make([]domain.Event, 0, batchSize),
		flushTimeout: flushTimeout,
		dlqProducer:  dlqProducer,
	}

	repository.wg.Add(1)
	go repository.flushLoop(ctx)

	return repository
}

func (r *BufferedEventRepository) Save(_ context.Context, event domain.Event) error {
	r.mutex.Lock()
	defer r.mutex.Unlock()

	r.buffer = append(r.buffer, event)

	if len(r.buffer) >= batchSize {
		return r.flush()
	}

	return nil
}

func (r *BufferedEventRepository) flushLoop(ctx context.Context) {
	defer r.wg.Done()

	ticker := time.NewTicker(flushInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			r.mutex.Lock()
			r.flush()
			r.mutex.Unlock()
			return
		case <-ticker.C:
			r.mutex.Lock()
			r.flush()
			r.mutex.Unlock()
		}
	}
}

func (r *BufferedEventRepository) flush() error {
	if len(r.buffer) == 0 {
		return nil
	}

	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		if err := r.trySend(); err != nil {
			lastErr = err
			r.logger.Warn("clickhouse flush failed, retrying",
				"attempt", attempt,
				"max", maxRetries,
				"error", err,
			)
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * 100 * time.Millisecond)
			}
			continue
		}
		r.logger.Info("flush clickhouse batch", "size", len(r.buffer))
		r.buffer = r.buffer[:0]
		return nil
	}

	r.logger.Error("clickhouse flush failed after retries, sending to DLQ",
		"size", len(r.buffer),
		"error", lastErr,
	)
	r.sendBufferToDLQ(lastErr)
	r.buffer = r.buffer[:0]
	return lastErr
}

func (r *BufferedEventRepository) trySend() error {
	ctx, cancel := context.WithTimeout(context.Background(), r.flushTimeout)
	defer cancel()

	batch, err := r.connection.PrepareBatch(ctx, `
		INSERT INTO events(id, source, type, timestamp, payload)
	`)
	if err != nil {
		return fmt.Errorf("prepare batch: %w", err)
	}

	for _, event := range r.buffer {
		payload, err := json.Marshal(event.Payload)
		if err != nil {
			return fmt.Errorf("marshal payload for event %s: %w", event.ID, err)
		}
		if err := batch.Append(event.ID, event.Source, string(event.Type), event.Timestamp, string(payload)); err != nil {
			return fmt.Errorf("append to batch: %w", err)
		}
	}

	if err := batch.Send(); err != nil {
		return fmt.Errorf("send batch: %w", err)
	}

	return nil
}

func (r *BufferedEventRepository) sendBufferToDLQ(flushErr error) {
	ctx, cancel := context.WithTimeout(context.Background(), dlqTimeout)
	defer cancel()

	for _, event := range r.buffer {
		payload, err := json.Marshal(event)
		if err != nil {
			r.logger.Error("failed to marshal event for DLQ, skipping", "event_id", event.ID, "error", err)
			continue
		}
		msg := messaging.DLQMessage{
			OriginalTopic: "clickhouse",
			Payload:       payload,
			Error:         flushErr.Error(),
			FailedAt:      time.Now().UTC(),
			Attempts:      maxRetries,
		}
		if err := r.dlqProducer.Publish(ctx, msg); err != nil {
			r.logger.Error("failed to send event to DLQ", "event_id", event.ID, "error", err)
		}
	}
}

func (r *BufferedEventRepository) Wait() {
	r.wg.Wait()
}
