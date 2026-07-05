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

// ---------------------------------------------------------------------------
// GORM 示例端点
// ---------------------------------------------------------------------------

// GetGormItem godoc
// @Summary      Get GORM item by ID
// @Description  演示 GORM 查询单条记录。DB_ENABLED=false 时返回模拟数据。
// @Tags         Test
// @Produce      json
// @Param        id path int true "Item ID"
// @Success      200 {object} response.APIResponse
// @Router       /test/gorm/{id} [get]
func (c *Controller) GetGormItem(ctx *echo.Context) error {
	idStr := ctx.Param("id")
	id, err := strconv.ParseUint(idStr, 10, 64)
	if err != nil {
		return response.Error(ctx, http.StatusBadRequest, 400, "invalid id")
	}

	item, err := c.service.GetGormItem(ctx.Request().Context(), uint(id))
	if err != nil {
		return response.Error(ctx, http.StatusInternalServerError, 500, err.Error())
	}

	return response.Success(ctx, item)
}

// ListGormItems godoc
// @Summary      List all GORM items
// @Description  演示 GORM 查询全部记录。DB_ENABLED=false 时返回模拟数据。
// @Tags         Test
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Router       /test/gorm [get]
func (c *Controller) ListGormItems(ctx *echo.Context) error {
	items, err := c.service.ListGormItems(ctx.Request().Context())
	if err != nil {
		return response.Error(ctx, http.StatusInternalServerError, 500, err.Error())
	}

	return response.Success(ctx, items)
}

// CreateGormItem godoc
// @Summary      Create a GORM item
// @Description  演示 GORM 创建记录。DB 未启用时返回错误。
// @Tags         Test
// @Produce      json
// @Param        name query string true "Item name"
// @Param        desc query string false "Item description"
// @Success      200 {object} response.APIResponse
// @Router       /test/gorm [post]
func (c *Controller) CreateGormItem(ctx *echo.Context) error {
	name := ctx.QueryParam("name")
	if name == "" {
		return response.Error(ctx, http.StatusBadRequest, 400, "name is required")
	}
	desc := ctx.QueryParam("desc")

	item, err := c.service.CreateGormItem(ctx.Request().Context(), name, desc)
	if err != nil {
		return response.Error(ctx, http.StatusInternalServerError, 500, err.Error())
	}

	return response.Success(ctx, item)
}
