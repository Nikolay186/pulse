package repository

import (
	"context"
	"pulse/internal/domain"
)

type EventRepository interface {
	Save(ctx context.Context, event domain.Event) error
}
