package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"pulse/internal/domain"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type EventProducer struct {
	producer *kafka.Producer
	topic    string
	logger   *slog.Logger
}

func NewEventProducer(brokers []string, topic string, logger *slog.Logger) (*EventProducer, error) {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": strings.Join(brokers, ","),
		"batch.size":        16384,
		"linger.ms":         5,
	})
	if err != nil {
		return nil, fmt.Errorf("create kafka producer: %w", err)
	}

	ep := &EventProducer{producer: producer, topic: topic, logger: logger}
	go ep.handleDeliveryReports()
	return ep, nil
}

func (ep *EventProducer) handleDeliveryReports() {
	for e := range ep.producer.Events() {
		msg, ok := e.(*kafka.Message)
		if !ok {
			continue
		}
		if msg.TopicPartition.Error != nil {
			ep.logger.Error("kafka delivery failed",
				"topic", *msg.TopicPartition.Topic,
				"error", msg.TopicPartition.Error,
			)
		}
	}
}

func (ep *EventProducer) Publish(_ context.Context, event domain.Event) error {
	payload, err := json.Marshal(event)
	if err != nil {
		return fmt.Errorf("marshal event: %w", err)
	}

	err = ep.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &ep.topic,
			Partition: kafka.PartitionAny,
		},
		Value: payload,
	}, nil)
	if err != nil {
		return fmt.Errorf("produce message: %w", err)
	}

	return nil
}

func (ep *EventProducer) Close() {
	ep.producer.Flush(5000)
	ep.producer.Close()
}
