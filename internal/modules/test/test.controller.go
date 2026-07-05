package test

import (
	"echo-template/pkg/response"

	"github.com/labstack/echo/v5"
)

// Controller 是测试模块控制器。
type Controller struct{}

// NewController 创建测试模块控制器。
func NewController() *Controller {
	return &Controller{}
}

// Hello godoc
// @Summary      Test endpoint
// @Description  Returns a unified JSON response from the minimal template.
// @Tags         Test
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Router       /test [get]
func (c *Controller) Hello(ctx *echo.Context) error {
	return response.Success(ctx, "echo-template is running")
}
