package health

import (
	"echo-template/config"
	pkgdb "echo-template/pkg/gorm"
	"echo-template/pkg/logger"
	pkgredis "echo-template/pkg/redis"

	"go.uber.org/fx"
)

var Module = fx.Module(
	"health",
	fx.Provide(NewHandlerFromConfig),
	fx.Invoke(RegisterRoutes),
)

// NewHandlerFromConfig 从配置读取就绪检查是否要求依赖可用。
func NewHandlerFromConfig(
	cfg config.Config,
	db pkgdb.Client,
	redis pkgredis.Client,
	log logger.Logger,
) *Handler {
	return NewHandler(cfg.Health().RequireDependencies, db, redis, log)
}
