package kafka

import (
	"context"
	"fmt"
	"strings"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
)

func EnsureTopicsExist(ctx context.Context, brokers []string, topics ...string) error {
	admin, err := kafka.NewAdminClient(&kafka.ConfigMap{
		"bootstrap.servers": strings.Join(brokers, ","),
	})
	if err != nil {
		return fmt.Errorf("create admin client: %w", err)
	}
	defer admin.Close()

	topicSpecs := make([]kafka.TopicSpecification, len(topics))
	for idx, topic := range topics {
		topicSpecs[idx] = kafka.TopicSpecification{
			Topic:             topic,
			NumPartitions:     1,
			ReplicationFactor: 1,
		}
	}

	results, err := admin.CreateTopics(ctx, topicSpecs)
	if err != nil {
		return fmt.Errorf("create topics: %w", err)
	}

	for _, result := range results {
		if result.Error.Code() != kafka.ErrNoError && result.Error.Code() != kafka.ErrTopicAlreadyExists {
			return fmt.Errorf("create topic %s: %w", result.Topic, result.Error)
		}
	}

	return nil
}
