// Package router wires the global Echo router.
//
// @title       echo-template API
// @version     1.0
// @description Echo + Fx API template with optional Redis, GORM, and a user module example.
// @BasePath    /api/v1
// @schemes     http https
package router

import (
	"echo-template/config"
	_ "echo-template/docs"
	customMw "echo-template/internal/middleware"
	"echo-template/pkg/logger"
	"echo-template/pkg/swaggerui"
	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"
)

func NewRouter(
	cfg config.Config,
	log logger.Logger,
) *echo.Echo {
	e := echo.New()

	e.Use(echomw.RequestID())
	e.Use(echomw.CORSWithConfig(echomw.CORSConfig{
		AllowOrigins:     cfg.HTTP().AllowOriginsList(),
		AllowMethods:     []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowHeaders:     []string{"Origin", "Content-Length", "Content-Type", "Authorization", "X-Request-ID"},
		AllowCredentials: true,
	}))
	e.Use(echomw.RequestLoggerWithConfig(echomw.RequestLoggerConfig{
		LogURI:       true,
		LogStatus:    true,
		LogMethod:    true,
		LogRequestID: true,
		LogLatency:   true,
		LogValuesFunc: func(c *echo.Context, v echomw.RequestLoggerValues) error {
			fields := []any{
				"request_id", v.RequestID,
				"method", v.Method,
				"uri", v.URI,
				"status", v.Status,
				"latency", v.Latency,
			}
			if v.Error != nil {
				fields = append(fields, "error", v.Error.Error())
			}
			log.Infow("request", fields...)
			return nil
		},
	}))
	e.Use(echomw.Recover())
	e.Use(echomw.ContextTimeoutWithConfig(echomw.ContextTimeoutConfig{
		Timeout: cfg.HTTP().RequestTimeout,
	}))

	e.HTTPErrorHandler = customMw.ErrorHandler(log)

	// Swagger UI
	if cfg.Swagger().Enabled {
		e.GET("/swagger/*", swaggerui.Handler("swagger"))
	}

	return e
}
