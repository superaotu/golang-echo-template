package cache

import (
	"echo-template/pkg/logger"
	pkgredis "echo-template/pkg/redis"
	"go.uber.org/fx"
)

var Module = fx.Module(
	"cache",
	fx.Provide(
		func(client pkgredis.Client, log logger.Logger) Cache {
			if client == nil || !client.Enabled() {
				log.Warn("cache - Redis is disabled, using unavailable cache placeholder")
			}

			return NewRedisCache(client)
		},
	),
)
