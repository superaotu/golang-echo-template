package gorm

import (
	"context"
	"fmt"

	"echo-template/pkg/logger"

	"github.com/caarlos0/env/v11"
	"go.uber.org/fx"
)

// Module 是 GORM 数据库的 Fx 模块。
// 业务模块通过依赖注入获取 Client 接口使用数据库。
var Module = fx.Module(
	"gorm",
	fx.Provide(
		parseConfig,
		NewDialector,
		NewClient,
	),
	fx.Invoke(registerLifecycle),
)

// parseConfig 从环境变量解析数据库配置。
func parseConfig() (Config, error) {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("gorm - parse config error: %w", err)
	}
	return cfg, nil
}

func registerLifecycle(
	lc fx.Lifecycle,
	cfg Config,
	log logger.Logger,
	client Client,
) {
	if !cfg.Enabled || !client.Enabled() {
		log.Info("gorm - disabled")
		return
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Infof("gorm - connecting to %s (%s)", cfg.DSN, cfg.Driver)

			sqlDB, err := client.Native().DB()
			if err != nil {
				return fmt.Errorf("gorm - get sql.DB failed: %w", err)
			}
			if err := sqlDB.PingContext(ctx); err != nil {
				return fmt.Errorf("gorm - ping failed: %w", err)
			}

			log.Info("gorm - connected")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("gorm - closing connection")
			return client.Close()
		},
	})
}
