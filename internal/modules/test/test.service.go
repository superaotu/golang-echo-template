package test

import (
	"context"
	"fmt"
	"time"

	"echo-template/pkg/cache"
	pkgdb "echo-template/pkg/gorm"
)

// Service 是测试模块的业务逻辑层。
type Service struct {
	cache cache.Cache
	db    pkgdb.Client
}

// NewService 创建测试模块的业务逻辑服务。
// db 在 DB_ENABLED=false 时为 disabledClient，业务层可安全调用 Native() 判空。
func NewService(cache cache.Cache, db pkgdb.Client) *Service {
	return &Service{cache: cache, db: db}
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

// ---------------------------------------------------------------------------
// GORM 数据库操作示例
// 以下方法演示如何在业务模块中使用 GORM Client 查询数据库。
// 当 DB_ENABLED=false 时 db.Native() 返回 nil，此时使用回退数据。
// ---------------------------------------------------------------------------

// GetGormItem 从数据库查询单条记录。
// 演示 GORM First 用法及 disabled 时的优雅降级。
func (s *Service) GetGormItem(ctx context.Context, id uint) (*GormItem, error) {
	// 当数据库未启用时，返回模拟数据
	if s.db.Native() == nil {
		return &GormItem{
			Name:        fmt.Sprintf("GormItem-%d (mock)", id),
			Description: "this is mocked data because DB is disabled",
		}, nil
	}

	var item GormItem
	if err := s.db.Native().WithContext(ctx).First(&item, id).Error; err != nil {
		return nil, fmt.Errorf("get gorm item failed: %w", err)
	}

	return &item, nil
}

// ListGormItems 从数据库查询所有记录。
// 演示 GORM Find 用法及 disabled 时的优雅降级。
func (s *Service) ListGormItems(ctx context.Context) ([]GormItem, error) {
	// 当数据库未启用时，返回模拟数据
	if s.db.Native() == nil {
		return []GormItem{
			{Name: "Mock-1", Description: "DB disabled, using mock data"},
			{Name: "Mock-2", Description: "DB disabled, using mock data"},
		}, nil
	}

	var items []GormItem
	if err := s.db.Native().WithContext(ctx).Find(&items).Error; err != nil {
		return nil, fmt.Errorf("list gorm items failed: %w", err)
	}

	return items, nil
}

// CreateGormItem 在数据库中创建一条记录。
// 演示 GORM Create 用法。
func (s *Service) CreateGormItem(ctx context.Context, name, desc string) (*GormItem, error) {
	if s.db.Native() == nil {
		return nil, fmt.Errorf("database is disabled, cannot create item")
	}

	item := GormItem{
		Name:        name,
		Description: desc,
	}

	if err := s.db.Native().WithContext(ctx).Create(&item).Error; err != nil {
		return nil, fmt.Errorf("create gorm item failed: %w", err)
	}

	return &item, nil
}
