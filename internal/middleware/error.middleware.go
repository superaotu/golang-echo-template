package middleware

import (
	appErrors "echo-template/pkg/errors"
	"echo-template/pkg/logger"
	"echo-template/pkg/response"

	"github.com/labstack/echo/v5"
)

// ErrorHandler 返回统一错误处理中间件。
func ErrorHandler(log logger.Logger) echo.HTTPErrorHandler {
	return func(c *echo.Context, err error) {

		apiErr := appErrors.FromError(err)

		// 仅记录服务端内部错误，避免普通业务错误刷日志。
		if apiErr.HTTPStatus >= 500 {
			log.Errorw(
				"internal server error",
				"error", apiErr.Message,
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
			)
		}

		_ = response.Error(c, apiErr.HTTPStatus, apiErr.Code, apiErr.Message)
	}
}
