package app

import (
	"context"
	"net/http"

	"echo-template/config"
	"echo-template/internal/modules"
	"echo-template/internal/router"
	api_router "echo-template/internal/router/api"
	"echo-template/pkg/httpserver"
	"echo-template/pkg/logger"
	"github.com/labstack/echo/v5"
	"go.uber.org/fx"
)

// Run creates objects via constructors.
func Run(cfg config.Config) {
	fx.New(
		fx.Supply(
			fx.Annotate(cfg, fx.As(new(config.Config))),
		),

		fx.Provide(
			func(cfg config.Config) logger.Logger {
				return logger.New(cfg.Log().Dir, cfg.Log().Level)
			},
			router.NewRouter,
			api_router.NewAPIRouter,
			func(cfg config.Config, handler *echo.Echo) httpserver.Server {
				return httpserver.New(handler, httpserver.Port(cfg.HTTP().Port))
			},
		),
		modules.APIModule,
		fx.Invoke(startHTTPServer),
	).Run()
}

func startHTTPServer(
	lc fx.Lifecycle,
	sd fx.Shutdowner,
	logger logger.Logger,
	httpServer httpserver.Server,
) {
	lc.Append(fx.Hook{
		OnStart: func(ctx context.Context) error {
			logger.Info("http server - Starting HTTP Server...")

			go func() {
				if err := httpServer.Start(); err != nil && err != http.ErrServerClosed {
					logger.Errorf("http server - Start error: %v", err)
					_ = sd.Shutdown()
				}
			}()

			logger.Info("http server - Listening on ", httpServer.GetAddress())
			return nil
		},
		OnStop: func(ctx context.Context) error {
			logger.Info("http server - Stopping HTTP Server...")
			err := httpServer.Shutdown()
			if err != nil {
				return err
			}
			logger.Info("http server - Shutting down")
			return nil
		},
	})
}
