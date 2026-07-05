package redis

import (
	"context"
	"fmt"

	"echo-template/pkg/logger"

	"github.com/caarlos0/env/v11"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"redis",
	fx.Provide(
		parseConfig,
		NewClient,
	),
	fx.Invoke(registerLifecycle),
)

// parseConfig 从环境变量解析 Redis 配置。
func parseConfig() (Config, error) {
	cfg := Config{}
	if err := env.Parse(&cfg); err != nil {
		return cfg, fmt.Errorf("redis - parse config error: %w", err)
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
		log.Info("redis - disabled")
		return
	}

	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			log.Infof("redis - connecting to %s", cfg.Addr)
			if err := client.Ping(ctx); err != nil {
				return err
			}
			log.Info("redis - connected")
			return nil
		},
		OnStop: func(ctx context.Context) error {
			log.Info("redis - closing connection")
			return client.Close()
		},
	})
}
