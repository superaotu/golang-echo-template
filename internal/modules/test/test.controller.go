package test

import (
	"echo-template/pkg/response"
	"net/http"
	"strconv"

	"github.com/labstack/echo/v5"
)

// Controller 是测试模块控制器。
type Controller struct {
	service *Service
}

// NewController 创建测试模块控制器。
func NewController(service *Service) *Controller {
	return &Controller{service: service}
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

// GetItem godoc
// @Summary      Get item by ID
// @Description  Returns an item with caching demo.
// @Tags         Test
// @Produce      json
// @Param        id path int true "Item ID"
// @Success      200 {object} response.APIResponse
// @Router       /test/{id} [get]
func (c *Controller) GetItem(ctx *echo.Context) error {
	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return response.Error(ctx, http.StatusBadRequest, 400, "invalid id")
	}

	item, err := c.service.GetItem(ctx.Request().Context(), id)
	if err != nil {
		return response.Error(ctx, http.StatusInternalServerError, 500, err.Error())
	}

	return response.Success(ctx, item)
}

// ListItems godoc
// @Summary      List all items
// @Description  Returns a list of items.
// @Tags         Test
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Router       /test [get]
func (c *Controller) ListItems(ctx *echo.Context) error {
	items, err := c.service.ListItems(ctx.Request().Context())
	if err != nil {
		return response.Error(ctx, http.StatusInternalServerError, 500, err.Error())
	}

	return response.Success(ctx, items)
}
