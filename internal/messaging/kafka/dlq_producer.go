package kafka

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"pulse/internal/messaging"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

type DLQProducer struct {
	producer *kafka.Producer
	topic    string
	logger   *slog.Logger
}

func NewDLQProducer(brokers []string, topic string, logger *slog.Logger) (*DLQProducer, error) {
	producer, err := kafka.NewProducer(&kafka.ConfigMap{
		"bootstrap.servers": strings.Join(brokers, ","),
		"batch.size":        16384,
		"linger.ms":         5,
	})
	if err != nil {
		return nil, fmt.Errorf("create dlq producer: %w", err)
	}

	dp := &DLQProducer{producer: producer, topic: topic, logger: logger}
	go dp.handleDeliveryReports()
	return dp, nil
}

func (dp *DLQProducer) handleDeliveryReports() {
	for e := range dp.producer.Events() {
		msg, ok := e.(*kafka.Message)
		if !ok {
			continue
		}
		if msg.TopicPartition.Error != nil {
			dp.logger.Error("dlq delivery failed",
				"topic", *msg.TopicPartition.Topic,
				"error", msg.TopicPartition.Error,
			)
		}
	}
}

func (dp *DLQProducer) Publish(_ context.Context, msg messaging.DLQMessage) error {
	payload, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("marshal dlq message: %w", err)
	}

	err = dp.producer.Produce(&kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &dp.topic,
			Partition: kafka.PartitionAny,
		},
		Value: payload,
	}, nil)
	if err != nil {
		return fmt.Errorf("produce dlq message: %w", err)
	}

	return nil
}

func (dp *DLQProducer) Close() {
	dp.producer.Flush(5000)
	dp.producer.Close()
}
