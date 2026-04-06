package clickhouse

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/ClickHouse/clickhouse-go/v2/lib/driver"
)

const maxConnectionRetries = 5

func NewConnection(ctx context.Context, host, port, database, user, password string) (driver.Conn, error) {
	chAddr := host + ":" + port
	var err error

	for attempt := 1; attempt <= maxConnectionRetries; attempt++ {
		connection, connErr := clickhouse.Open(&clickhouse.Options{
			Addr: []string{chAddr},
			Auth: clickhouse.Auth{
				Database: database,
				Username: user,
				Password: password,
			},
		})
		if connErr != nil {
			err = connErr
			slog.Warn("failed to connect to clickhouse, retrying connection", "attempt", attempt, "maxRetries", maxRetries, "error", connErr)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		pingErr := connection.Ping(ctx)
		if pingErr != nil {
			err = pingErr
			slog.Warn("failed to ping clickhouse, retrying connection", "attempt", attempt, "maxRetries", maxRetries, "error", pingErr)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		return connection, nil
	}

	return nil, fmt.Errorf("failed to connect to clickhouse after %d attempts: %w", maxRetries, err)
}
