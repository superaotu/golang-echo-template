package modules

import (
	testmodule "echo-template/internal/modules/test"
	"go.uber.org/fx"
)

var APIModule = fx.Module(
	"api",
	testmodule.Module,
)
