package gorm

import (
	"fmt"

	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"
)

// NewDialector 根据驱动类型创建对应的 GORM Dialector。
// 支持 mysql / postgres / sqlite3 / sqlite。
func NewDialector(cfg Config) (gorm.Dialector, error) {
	if !cfg.Enabled {
		return nil, nil
	}

	switch cfg.Driver {
	case "mysql":
		return mysql.Open(cfg.DSN), nil
	case "postgres", "postgresql":
		return postgres.Open(cfg.DSN), nil
	case "sqlite3", "sqlite":
		return sqlite.Open(cfg.DSN), nil
	default:
		return nil, fmt.Errorf("gorm - unsupported driver: %s", cfg.Driver)
	}
}
