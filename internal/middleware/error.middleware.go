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
				"error", apiErr.Error(),
				"method", c.Request().Method,
				"path", c.Request().URL.Path,
				"request_id", c.Response().Header().Get(echo.HeaderXRequestID),
			)
		}

		// 响应已提交（超时、客户端断开等）时不再重复写入。
		if res, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil && res.Committed {
			return
		}

		if writeErr := response.Error(c, apiErr.HTTPStatus, apiErr.Code, apiErr.Message); writeErr != nil {
			log.Errorw("write error response failed", "error", writeErr.Error())
		}
	}
}
