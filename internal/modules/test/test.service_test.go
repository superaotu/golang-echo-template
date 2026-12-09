package test

import (
	"context"
	"testing"
	"time"

	"echo-template/pkg/cache"
	pkgdb "echo-template/pkg/gorm"
)

func TestListItems_CacheHitReturnsItems(t *testing.T) {
	db, err := pkgdb.NewClient(pkgdb.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	service := NewService(newMemoryCache(), db)

	first, err := service.ListItems(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	second, err := service.ListItems(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if len(first) != 2 || len(second) != 2 || second[0].Name != first[0].Name {
		t.Fatalf("cache hit dropped the list: first=%v second=%v", first, second)
	}
}

type memoryCache struct {
	values map[string]string
}

func newMemoryCache() cache.Cache {
	return &memoryCache{values: map[string]string{}}
}

func (c *memoryCache) Get(_ context.Context, key string) (string, error) {
	value, ok := c.values[key]
	if !ok {
		return "", cache.ErrCacheMiss
	}
	return value, nil
}

func (c *memoryCache) Set(_ context.Context, key string, value string, _ time.Duration) error {
	c.values[key] = value
	return nil
}

func (c *memoryCache) Delete(_ context.Context, keys ...string) error {
	for _, key := range keys {
		delete(c.values, key)
	}
	return nil
}

func (c *memoryCache) Expire(context.Context, string, time.Duration) error {
	return nil
}
