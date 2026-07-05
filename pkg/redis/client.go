package redis

import (
	"context"
	"fmt"

	goredis "github.com/redis/go-redis/v9"
)

// Client exposes the Redis client with a small lifecycle-aware surface.
type Client interface {
	Enabled() bool
	Native() *goredis.Client
	Ping(ctx context.Context) error
	Close() error
}

type clientImpl struct {
	client *goredis.Client
}

type disabledClient struct{}

var _ Client = (*clientImpl)(nil)
var _ Client = (*disabledClient)(nil)

// NewClient creates a Redis client from config.
func NewClient(cfg Config) (Client, error) {
	if !cfg.Enabled {
		return &disabledClient{}, nil
	}

	client := goredis.NewClient(&goredis.Options{
		Addr:         cfg.Addr,
		Password:     cfg.Password,
		DB:           cfg.DB,
		DialTimeout:  cfg.DialTimeout,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
	})

	return &clientImpl{client: client}, nil
}

func (c *clientImpl) Enabled() bool {
	return true
}

func (c *clientImpl) Native() *goredis.Client {
	return c.client
}

func (c *clientImpl) Ping(ctx context.Context) error {
	if err := c.client.Ping(ctx).Err(); err != nil {
		return fmt.Errorf("redis ping failed: %w", err)
	}

	return nil
}

func (c *clientImpl) Close() error {
	if err := c.client.Close(); err != nil {
		return fmt.Errorf("redis close failed: %w", err)
	}

	return nil
}

func (c *disabledClient) Enabled() bool {
	return false
}

func (c *disabledClient) Native() *goredis.Client {
	return nil
}

func (c *disabledClient) Ping(ctx context.Context) error {
	return nil
}

func (c *disabledClient) Close() error {
	return nil
}
