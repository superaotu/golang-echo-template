package response

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// APIResponse 是统一的接口响应结构。
type APIResponse struct {
	Code Code   `json:"code"`
	Data any    `json:"data"`
	Msg  string `json:"msg"`
}

// JSON 返回统一 JSON 响应。
func JSON(ctx *echo.Context, httpStatus int, code Code, data any, msg string) error {
	return ctx.JSON(httpStatus, APIResponse{
		Code: code,
		Data: data,
		Msg:  msg,
	})
}

// OK 返回成功响应。
func Success(ctx *echo.Context, data any) error {
	return JSON(ctx, http.StatusOK, CodeSuccess, data, "success")
}

// Error 返回失败响应。
func Error(ctx *echo.Context, httpStatus int, code Code, msg string) error {
	return JSON(ctx, httpStatus, code, nil, msg)
}
