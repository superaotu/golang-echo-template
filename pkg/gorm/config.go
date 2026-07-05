package gorm

import "time"

// Config 是数据库连接配置。
type Config struct {
	Enabled     bool          `env:"DB_ENABLED" envDefault:"false"`
	Driver      string        `env:"DB_DRIVER" envDefault:"mysql"`
	DSN         string        `env:"DB_DSN" envDefault:""`
	MaxOpenConn int           `env:"DB_MAX_OPEN_CONN" envDefault:"25"`
	MaxIdleConn int           `env:"DB_MAX_IDLE_CONN" envDefault:"10"`
	MaxLifetime time.Duration `env:"DB_MAX_LIFETIME" envDefault:"10m"`
	MaxIdleTime time.Duration `env:"DB_MAX_IDLE_TIME" envDefault:"5m"`
}
