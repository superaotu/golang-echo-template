package test

import (
	"strconv"

	appErrors "echo-template/pkg/errors"
	"echo-template/pkg/response"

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
// @Description  Returns an item and demonstrates the cache abstraction.
// @Tags         Test
// @Produce      json
// @Param        id path int true "Item ID"
// @Success      200 {object} response.APIResponse
// @Router       /test/{id} [get]
func (c *Controller) GetItem(ctx *echo.Context) error {
	id, err := strconv.Atoi(ctx.Param("id"))
	if err != nil {
		return appErrors.NewAPIError(400, response.CodeBadRequest, "invalid id")
	}

	item, err := c.service.GetItem(ctx.Request().Context(), id)
	if err != nil {
		return err
	}

	return response.Success(ctx, item)
}

// ListItems godoc
// @Summary      List all items
// @Description  Returns a list of items. Cached values are JSON, not a placeholder.
// @Tags         Test
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Router       /test/list [get]
func (c *Controller) ListItems(ctx *echo.Context) error {
	items, err := c.service.ListItems(ctx.Request().Context())
	if err != nil {
		return err
	}

	return response.Success(ctx, items)
}

// GetGormItem godoc
// @Summary      Get GORM item by ID
// @Description  Demonstrates a GORM query. Returns mock data when DB_ENABLED=false.
// @Tags         Test
// @Produce      json
// @Param        id path int true "Item ID"
// @Success      200 {object} response.APIResponse
// @Router       /test/gorm/{id} [get]
func (c *Controller) GetGormItem(ctx *echo.Context) error {
	id, err := strconv.ParseUint(ctx.Param("id"), 10, 64)
	if err != nil {
		return appErrors.NewAPIError(400, response.CodeBadRequest, "invalid id")
	}

	item, err := c.service.GetGormItem(ctx.Request().Context(), uint(id))
	if err != nil {
		return err
	}

	return response.Success(ctx, item)
}

// ListGormItems godoc
// @Summary      List all GORM items
// @Description  Demonstrates a GORM list query. Returns mock data when DB_ENABLED=false.
// @Tags         Test
// @Produce      json
// @Success      200 {object} response.APIResponse
// @Router       /test/gorm [get]
func (c *Controller) ListGormItems(ctx *echo.Context) error {
	items, err := c.service.ListGormItems(ctx.Request().Context())
	if err != nil {
		return err
	}

	return response.Success(ctx, items)
}

// CreateGormItem godoc
// @Summary      Create a GORM item
// @Description  Demonstrates a GORM insert. Returns 503 when the database is disabled.
// @Tags         Test
// @Accept       json
// @Produce      json
// @Param        request body CreateGormItemRequest true "item"
// @Success      200 {object} response.APIResponse
// @Router       /test/gorm [post]
func (c *Controller) CreateGormItem(ctx *echo.Context) error {
	var req CreateGormItemRequest
	if err := ctx.Bind(&req); err != nil {
		return appErrors.WrapAPIError(appErrors.ErrBadRequest, err)
	}
	if req.Name == "" {
		return appErrors.NewAPIError(400, response.CodeBadRequest, "name is required")
	}

	item, err := c.service.CreateGormItem(ctx.Request().Context(), req.Name, req.Description)
	if err != nil {
		return err
	}

	return response.Success(ctx, item)
}
