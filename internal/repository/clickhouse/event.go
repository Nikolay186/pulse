package clickhouse

import (
	"context"
	"encoding/json"
	"fmt"
	"pulse/internal/domain"

	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

type EventRepository struct {
	connection driver.Conn
}

func NewEventRepository(connection driver.Conn) *EventRepository {
	return &EventRepository{connection: connection}
}

func (er *EventRepository) Save(ctx context.Context, event domain.Event) error {
	payload, err := json.Marshal(event.Payload)
	if err != nil {
		return fmt.Errorf("marshal payload: %w", err)
	}

	err = er.connection.Exec(ctx, `
		INSERT INTO events(id, source, type, timestamp, payload)
		VALUES(?, ?, ?, ?, ?)
	`, event.ID, event.Source, string(event.Type), event.Timestamp, string(payload))
	if err != nil {
		return fmt.Errorf("ch insert event: %w", err)
	}

	return nil
}
