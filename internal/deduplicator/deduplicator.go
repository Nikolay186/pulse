package deduplicator

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

const ttl = 24 * time.Hour

type Deduplicator interface {
	IsDuplicate(ctx context.Context, eventId string) (bool, error)
}

type RedisDeduplicator struct {
	client *redis.Client
}

func NewRedisDeduplicator(client *redis.Client) *RedisDeduplicator {
	return &RedisDeduplicator{client: client}
}

func (rd *RedisDeduplicator) IsDuplicate(ctx context.Context, eventId string) (bool, error) {
	key := fmt.Sprintf("deduplicator:event:%s", eventId)

	_, err := rd.client.SetArgs(ctx, key, eventId, redis.SetArgs{Mode: string(redis.NX), TTL: ttl}).Result()
	if err == redis.Nil {
		return true, nil
	}

	if err != nil {
		return false, fmt.Errorf("redis setnx: %w", err)
	}

	return false, nil
}
