package redis

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/redis/go-redis/v9"
)

const maxRetries = 5

func NewClient(ctx context.Context, url string) (*redis.Client, error) {
	client := redis.NewClient(&redis.Options{Addr: url})

	var err error
	for attempt := 1; attempt <= maxRetries; attempt++ {
		if err = client.Ping(ctx).Err(); err == nil {
			return client, nil
		}
		slog.Warn("failed to connect to redis, retrying",
			"attempt", attempt,
			"max", maxRetries,
			"error", err,
		)
		time.Sleep(time.Duration(attempt) * time.Second)
	}

	return nil, fmt.Errorf("connect to redis after %d attempts: %w", maxRetries, err)
}
