package test

import "go.uber.org/fx"

var Module = fx.Module(
	"test",
	fx.Provide(
		NewService,
		NewController,
	),
	fx.Invoke(RegisterRoutes),
)
