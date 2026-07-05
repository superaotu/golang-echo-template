package test

import "go.uber.org/fx"

var Module = fx.Module(
	"test",
	fx.Provide(
		NewController,
	),
	fx.Invoke(RegisterRoutes),
)
