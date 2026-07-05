package test

import (
	"context"
	"fmt"
	"time"

	"echo-template/pkg/cache"
)

// Service 是测试模块的业务逻辑层。
type Service struct {
	cache cache.Cache
}

// NewService 创建测试模块的业务逻辑服务。
func NewService(cache cache.Cache) *Service {
	return &Service{cache: cache}
}

// GetItem 根据 ID 获取数据（演示缓存用法）。
func (s *Service) GetItem(ctx context.Context, id int) (*Item, error) {
	// 尝试从缓存获取
	cacheKey := fmt.Sprintf("test:item:%d", id)
	if val, err := s.cache.Get(ctx, cacheKey); err == nil {
		// 模拟反序列化
		return &Item{ID: id, Name: val, Description: "from cache"}, nil
	}

	// 模拟数据库查询
	item := &Item{
		ID:          id,
		Name:        fmt.Sprintf("Item-%d", id),
		Description: "a sample item from database",
	}

	// 写入缓存（5分钟过期）
	_ = s.cache.Set(ctx, cacheKey, item.Name, 5*time.Minute)

	return item, nil
}

// ListItems 返回测试数据列表。
func (s *Service) ListItems(ctx context.Context) ([]Item, error) {
	// 尝试从缓存获取列表
	if val, err := s.cache.Get(ctx, "test:items"); err == nil {
		_ = val
		return nil, nil // 演示简化，实际应反序列化 JSON
	}

	// 模拟数据库查询
	items := []Item{
		{ID: 1, Name: "Item-1", Description: "first item"},
		{ID: 2, Name: "Item-2", Description: "second item"},
	}

	// 写入缓存
	_ = s.cache.Set(ctx, "test:items", "cached", 5*time.Minute)

	return items, nil
}
