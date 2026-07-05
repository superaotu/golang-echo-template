package cache

import (
	"context"
	"errors"
	"time"

	pkgredis "echo-template/pkg/redis"
	goredis "github.com/redis/go-redis/v9"
)

type redisCache struct {
	client pkgredis.Client
}

// NewRedisCache creates a cache backed by Redis.
func NewRedisCache(client pkgredis.Client) Cache {
	if client == nil || !client.Enabled() {
		return newNoopCache()
	}

	return &redisCache{client: client}
}

func (c *redisCache) Get(ctx context.Context, key string) (string, error) {
	value, err := c.client.Native().Get(ctx, key).Result()
	if err == nil {
		return value, nil
	}

	if errors.Is(err, goredis.Nil) {
		return "", ErrCacheMiss
	}

	return "", err
}

func (c *redisCache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return c.client.Native().Set(ctx, key, value, ttl).Err()
}

func (c *redisCache) Delete(ctx context.Context, keys ...string) error {
	if len(keys) == 0 {
		return nil
	}

	return c.client.Native().Del(ctx, keys...).Err()
}

func (c *redisCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return c.client.Native().Expire(ctx, key, ttl).Err()
}
