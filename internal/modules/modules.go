package modules

import (
	testmodule "echo-template/internal/modules/test"
	"echo-template/pkg/cache"
	pkgredis "echo-template/pkg/redis"
	"go.uber.org/fx"
)

var APIModule = fx.Module(
	"api",
	pkgredis.Module,
	cache.Module,
	testmodule.Module,
)
