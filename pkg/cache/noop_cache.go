package cache

import (
	"context"
	"time"
)

type noopCache struct{}

func newNoopCache() Cache {
	return &noopCache{}
}

func (c *noopCache) Get(ctx context.Context, key string) (string, error) {
	return "", ErrCacheUnavailable
}

func (c *noopCache) Set(ctx context.Context, key string, value string, ttl time.Duration) error {
	return ErrCacheUnavailable
}

func (c *noopCache) Delete(ctx context.Context, keys ...string) error {
	return ErrCacheUnavailable
}

func (c *noopCache) Expire(ctx context.Context, key string, ttl time.Duration) error {
	return ErrCacheUnavailable
}
