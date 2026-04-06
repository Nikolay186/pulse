package messaging

import (
	"context"
	"pulse/internal/domain"
)

type EventProducer interface {
	Publish(ctx context.Context, event domain.Event) error
}
