package gorm

import (
	"fmt"
	"strings"

	"gorm.io/gorm"
)

// Client 暴露 GORM DB 实例，提供生命周期友好的抽象接口。
type Client interface {
	// Enabled 返回数据库是否已启用。
	Enabled() bool
	// Native 返回原生 *gorm.DB 实例，供业务模块使用。
	Native() *gorm.DB
	// Close 关闭数据库连接。
	Close() error
}

type clientImpl struct {
	db *gorm.DB
}

type disabledClient struct{}

var _ Client = (*clientImpl)(nil)
var _ Client = (*disabledClient)(nil)

// NewClient 根据配置创建 GORM 数据库客户端。
func NewClient(cfg Config, dialector gorm.Dialector) (Client, error) {
	if !cfg.Enabled {
		return &disabledClient{}, nil
	}
	if strings.TrimSpace(cfg.DSN) == "" {
		return nil, fmt.Errorf("gorm - DB_DSN is required when DB_ENABLED=true")
	}

	db, err := gorm.Open(dialector, &gorm.Config{
		SkipDefaultTransaction: true,
		PrepareStmt:            true,
		// 把驱动错误翻译成 gorm.ErrDuplicatedKey 等，便于业务层判断。
		TranslateError: true,
	})
	if err != nil {
		return nil, fmt.Errorf("gorm - open failed: %w", err)
	}

	sqlDB, err := db.DB()
	if err != nil {
		return nil, fmt.Errorf("gorm - get sql.DB failed: %w", err)
	}

	sqlDB.SetMaxOpenConns(cfg.MaxOpenConn)
	sqlDB.SetMaxIdleConns(cfg.MaxIdleConn)
	sqlDB.SetConnMaxLifetime(cfg.MaxLifetime)
	sqlDB.SetConnMaxIdleTime(cfg.MaxIdleTime)

	return &clientImpl{db: db}, nil
}

func (c *clientImpl) Enabled() bool {
	return true
}

func (c *clientImpl) Native() *gorm.DB {
	return c.db
}

func (c *clientImpl) Close() error {
	sqlDB, err := c.db.DB()
	if err != nil {
		return fmt.Errorf("gorm - get sql.DB failed: %w", err)
	}
	if err := sqlDB.Close(); err != nil {
		return fmt.Errorf("gorm - close failed: %w", err)
	}
	return nil
}

func (c *disabledClient) Enabled() bool {
	return false
}

func (c *disabledClient) Native() *gorm.DB {
	return nil
}

func (c *disabledClient) Close() error {
	return nil
}
