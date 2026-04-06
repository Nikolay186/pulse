package consumer

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"pulse/internal/domain"
	"pulse/internal/messaging"
	"strings"
	"sync"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

const maxRetries = 3

type StatsProcessor interface {
	Process(ctx context.Context, event domain.Event) error
}

type EventConsumer struct {
	consumer     *kafka.Consumer
	logger       *slog.Logger
	statsService StatsProcessor
	dlqProducer  messaging.DLQProducer
}

func NewEventConsumer(brokers []string, groupId string, logger *slog.Logger, ss StatsProcessor, dlqProducer messaging.DLQProducer) (*EventConsumer, error) {
	consumer, err := kafka.NewConsumer(&kafka.ConfigMap{
		"bootstrap.servers":  strings.Join(brokers, ","),
		"group.id":           groupId,
		"auto.offset.reset":  "earliest",
		"enable.auto.commit": false,
	})
	if err != nil {
		return nil, fmt.Errorf("create kafka consumer: %w", err)
	}
	if err := consumer.Subscribe(messaging.TopicEvents, nil); err != nil {
		return nil, fmt.Errorf("subscribe to topic: %w", err)
	}

	return &EventConsumer{consumer: consumer, logger: logger, statsService: ss, dlqProducer: dlqProducer}, nil
}

func (ec *EventConsumer) Start(ctx context.Context, wg *sync.WaitGroup) {
	defer wg.Done()
	defer ec.consumer.Close()

	for {
		select {
		case <-ctx.Done():
			ec.logger.Info("consumer stopping")
			return
		default:
			msg, err := ec.consumer.ReadMessage(100)
			var kafkaErr kafka.Error
			if err != nil {
				if errors.As(err, &kafkaErr) && kafkaErr.Code() != kafka.ErrTimedOut {
					ec.logger.Error("failed to read message", "error", err)
				}
				continue
			}

			var event domain.Event
			if err := json.Unmarshal(msg.Value, &event); err != nil {
				ec.logger.Error("failed to unmarshal event", "error", err)
				ec.commitOffset(msg)
				continue
			}

			ec.logger.Info("received event", "id", event.ID, "source", event.Source, "type", event.Type)
			ec.processWithRetry(ctx, event, msg.Value)
			ec.commitOffset(msg)
		}
	}
}

func (ec *EventConsumer) commitOffset(msg *kafka.Message) {
	if _, err := ec.consumer.CommitMessage(msg); err != nil {
		ec.logger.Error("failed to commit offset", "error", err)
	}
}

func (ec *EventConsumer) processWithRetry(ctx context.Context, event domain.Event, rawPayload []byte) {
	var lastErr error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		if err := ec.statsService.Process(ctx, event); err != nil {
			lastErr = err
			ec.logger.Warn("failed to process event, retrying",
				"id", event.ID,
				"attempt", attempt,
				"max", maxRetries,
				"error", err,
			)
			if attempt < maxRetries {
				time.Sleep(time.Duration(attempt) * 100 * time.Millisecond)
			}
			continue
		}
		return
	}

	ec.logger.Error("failed to process event after retries, sending to DLQ",
		"id", event.ID,
		"error", lastErr,
	)
	dlqMsg := messaging.DLQMessage{
		OriginalTopic: messaging.TopicEvents,
		Payload:       rawPayload,
		Error:         lastErr.Error(),
		FailedAt:      time.Now().UTC(),
		Attempts:      maxRetries,
	}
	if err := ec.dlqProducer.Publish(ctx, dlqMsg); err != nil {
		ec.logger.Error("failed to send event to DLQ", "id", event.ID, "error", err)
	}
}
