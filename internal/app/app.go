package app

import (
	"context"
	"errors"
	"net/http"

	"echo-template/config"
	"echo-template/internal/modules"
	"echo-template/internal/router"
	api_router "echo-template/internal/router/api"
	"echo-template/pkg/httpserver"
	"echo-template/pkg/logger"

	"github.com/labstack/echo/v5"
	"go.uber.org/fx"
	"go.uber.org/fx/fxevent"
)

// Run creates objects via constructors.
func Run(cfg config.Config) {
	fx.New(
		// 必须按接口类型提供，fx.Supply 会按具体类型（*config.configImpl）注册。
		fx.Provide(func() config.Config { return cfg }),
		fx.Provide(
			provideLogger,
			router.NewRouter,
			api_router.NewAPIRouter,
			provideHTTPServer,
		),
		fx.WithLogger(func(log logger.Logger) fxevent.Logger {
			return &fxevent.ZapLogger{Logger: log.Logger()}
		}),
		modules.APIModule,
		fx.Invoke(startHTTPServer),
	).Run()
}

func provideLogger(lc fx.Lifecycle, cfg config.Config) logger.Logger {
	log := logger.New(cfg.Log().Dir, cfg.Log().Level)
	lc.Append(fx.Hook{
		OnStop: func(context.Context) error {
			return log.Sync()
		},
	})
	return log
}

func provideHTTPServer(cfg config.Config, handler *echo.Echo) httpserver.Server {
	httpCfg := cfg.HTTP()
	return httpserver.New(
		handler,
		httpserver.Port(httpCfg.Port),
		httpserver.ReadTimeout(httpCfg.ReadTimeout),
		httpserver.ReadHeaderTimeout(httpCfg.ReadHeaderTimeout),
		httpserver.WriteTimeout(httpCfg.WriteTimeout),
		httpserver.IdleTimeout(httpCfg.IdleTimeout),
		httpserver.ShutdownTimeout(httpCfg.ShutdownTimeout),
	)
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
				if err := httpServer.Start(); err != nil && !errors.Is(err, http.ErrServerClosed) {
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
