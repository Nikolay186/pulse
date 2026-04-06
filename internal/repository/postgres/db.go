package postgres

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

const maxRetries = 5

func NewPool(ctx context.Context, connectionString string) (*pgxpool.Pool, error) {
	var err error

	for attempt := 1; attempt <= maxRetries; attempt++ {
		pool, connErr := pgxpool.New(ctx, connectionString)

		if connErr != nil {
			err = connErr
			slog.Warn("failed to connect to postgres, retrying", "attempt", attempt, "maxRetries", maxRetries, "error", connErr)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		pingErr := pool.Ping(ctx)
		if pingErr != nil {
			err = pingErr
			slog.Warn("failed to ping postgres, retrying", "attempt", attempt, "maxRetries", maxRetries, "error", pingErr)
			time.Sleep(time.Duration(attempt) * time.Second)
			continue
		}

		return pool, nil
	}

	return nil, fmt.Errorf("connect to postgres after %d attempts: %w", maxRetries, err)
}
