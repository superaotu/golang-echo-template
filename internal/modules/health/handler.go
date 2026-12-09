package health

import (
	"net/http"

	pkgdb "echo-template/pkg/gorm"
	"echo-template/pkg/logger"
	pkgredis "echo-template/pkg/redis"
	"echo-template/pkg/response"

	"github.com/labstack/echo/v5"
)

// Handler reports process liveness and dependency readiness.
type Handler struct {
	requireDependencies bool
	db                  pkgdb.Client
	redis               pkgredis.Client
	log                 logger.Logger
}

// NewHandler 创建健康检查处理器。
// requireDependencies 为 true 时，依赖被显式关闭会判定为未就绪。
func NewHandler(requireDependencies bool, db pkgdb.Client, redis pkgredis.Client, log logger.Logger) *Handler {
	return &Handler{
		requireDependencies: requireDependencies,
		db:                  db,
		redis:               redis,
		log:                 log,
	}
}

func RegisterRoutes(e *echo.Echo, handler *Handler) {
	e.GET("/health", handler.Live)
	e.GET("/ready", handler.Ready)
}

func (h *Handler) Live(ctx *echo.Context) error {
	return response.Success(ctx, map[string]string{"status": "ok"})
}

func (h *Handler) Ready(ctx *echo.Context) error {
	checks := map[string]string{}
	ready := true

	if h.db == nil || !h.db.Enabled() || h.db.Native() == nil {
		checks["database"] = "disabled"
		if h.requireDependencies {
			ready = false
		}
	} else if err := pingDatabase(ctx, h.db); err != nil {
		h.log.Errorw("readiness database check failed", "error", err.Error())
		checks["database"] = "unavailable"
		ready = false
	} else {
		checks["database"] = "ok"
	}

	if h.redis == nil || !h.redis.Enabled() {
		checks["redis"] = "disabled"
		if h.requireDependencies {
			ready = false
		}
	} else if err := h.redis.Ping(ctx.Request().Context()); err != nil {
		h.log.Errorw("readiness redis check failed", "error", err.Error())
		checks["redis"] = "unavailable"
		ready = false
	} else {
		checks["redis"] = "ok"
	}

	data := map[string]any{
		"status": "ok",
		"checks": checks,
	}
	if ready {
		return response.Success(ctx, data)
	}

	data["status"] = "not_ready"
	return response.JSON(ctx, http.StatusServiceUnavailable, response.CodeServiceUnavailable, data, "not ready")
}

func pingDatabase(ctx *echo.Context, db pkgdb.Client) error {
	sqlDB, err := db.Native().DB()
	if err != nil {
		return err
	}
	return sqlDB.PingContext(ctx.Request().Context())
}
