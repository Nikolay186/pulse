package postgres

import (
	"context"
	"fmt"
	"pulse/internal/domain"

	"github.com/jackc/pgx/v5/pgxpool"
)

type EventRepository struct {
	db *pgxpool.Pool
}

func NewEventRepository(db *pgxpool.Pool) *EventRepository {
	return &EventRepository{db: db}
}

func (er *EventRepository) Save(ctx context.Context, event domain.Event) error {
	_, err := er.db.Exec(ctx,
		`INSERT INTO events (id, source, type, timestamp, payload) VALUES ($1, $2, $3, $4, $5)`,
		event.ID, event.Source, event.Type, event.Timestamp, event.Payload)
	if err != nil {
		return fmt.Errorf("insert event: %w", err)
	}

	return nil
}
