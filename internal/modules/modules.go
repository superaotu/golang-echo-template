package modules

import (
	healthmodule "echo-template/internal/modules/health"
	testmodule "echo-template/internal/modules/test"
	usermodule "echo-template/internal/modules/user"
	"echo-template/pkg/cache"
	pkgdb "echo-template/pkg/gorm"
	pkgredis "echo-template/pkg/redis"

	"go.uber.org/fx"
)

// InfraModules 汇聚基础设施层模块（与业务无关的通用能力）。
// 新增基础设施模块时在此添加。
var InfraModules = fx.Options(
	pkgredis.Module,
	pkgdb.Module,
	cache.Module,
	healthmodule.Module,
)

// BusinessModules 汇聚业务模块。
// 新增业务模块时在此添加。
var BusinessModules = fx.Options(
	testmodule.Module,
	usermodule.Module,
)

// APIModule 是整个应用的顶层模块，组合基础设施与业务。
var APIModule = fx.Options(
	InfraModules,
	BusinessModules,
)
