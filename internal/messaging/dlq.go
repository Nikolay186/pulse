package messaging

import (
	"context"
	"time"
)

type DLQMessage struct {
	OriginalTopic string    `json:"original_topic"`
	Payload       []byte    `json:"payload"`
	Error         string    `json:"error"`
	FailedAt      time.Time `json:"failed_at"`
	Attempts      int       `json:"attempts"`
}

type DLQProducer interface {
	Publish(ctx context.Context, msg DLQMessage) error
}
