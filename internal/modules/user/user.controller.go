package user

import (
	"echo-template/pkg/response"
	"strconv"

	appErrors "echo-template/pkg/errors"

	"github.com/labstack/echo/v5"
)

// Controller 是用户模块控制器。
type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

func (c *Controller) GetUserInfo(ctx *echo.Context) error {
	id, err := parseUintParam(ctx.QueryParam("id"))
	if err != nil {
		return err
	}

	data, err := c.service.GetUserInfo(ctx.Request().Context(), id)
	if err != nil {
		return err
	}

	return response.Success(ctx, data)
}

func (c *Controller) GetUserList(ctx *echo.Context) error {
	page, err := parseOptionalInt(ctx.QueryParam("page"), 1)
	if err != nil {
		return err
	}
	pageSize, err := parseOptionalInt(ctx.QueryParam("pageSize"), 20)
	if err != nil {
		return err
	}

	var status int8
	if rawStatus := ctx.QueryParam("status"); rawStatus != "" {
		value, err := strconv.Atoi(rawStatus)
		if err != nil {
			return appErrors.NewAPIError(400, 40000, "status is invalid")
		}
		status = int8(value)
	}

	data, err := c.service.GetUserList(ctx.Request().Context(), GetUserListQuery{
		Page:     page,
		PageSize: pageSize,
		Keyword:  ctx.QueryParam("keyword"),
		Status:   status,
	})
	if err != nil {
		return err
	}

	return response.Success(ctx, data)
}

func (c *Controller) CreateUser(ctx *echo.Context) error {
	var req CreateUserRequest
	if err := ctx.Bind(&req); err != nil {
		return appErrors.WrapAPIError(appErrors.ErrBadRequest, err)
	}

	data, err := c.service.CreateUser(ctx.Request().Context(), req)
	if err != nil {
		return err
	}

	return response.Success(ctx, data)
}

func (c *Controller) UpdateUserInfo(ctx *echo.Context) error {
	var req UpdateUserInfoRequest
	if err := ctx.Bind(&req); err != nil {
		return appErrors.WrapAPIError(appErrors.ErrBadRequest, err)
	}

	if err := c.service.UpdateUserInfo(ctx.Request().Context(), req); err != nil {
		return err
	}

	return response.Success(ctx, true)
}

func (c *Controller) UpdateUserStatus(ctx *echo.Context) error {
	var req UpdateUserStatusRequest
	if err := ctx.Bind(&req); err != nil {
		return appErrors.WrapAPIError(appErrors.ErrBadRequest, err)
	}

	if err := c.service.UpdateUserStatus(ctx.Request().Context(), req); err != nil {
		return err
	}

	return response.Success(ctx, true)
}

func (c *Controller) ResetUserPassword(ctx *echo.Context) error {
	var req ResetUserPasswordRequest
	if err := ctx.Bind(&req); err != nil {
		return appErrors.WrapAPIError(appErrors.ErrBadRequest, err)
	}

	if err := c.service.ResetUserPassword(ctx.Request().Context(), req); err != nil {
		return err
	}

	return response.Success(ctx, true)
}

func (c *Controller) DeleteUser(ctx *echo.Context) error {
	var req DeleteUserRequest
	if err := ctx.Bind(&req); err != nil {
		return appErrors.WrapAPIError(appErrors.ErrBadRequest, err)
	}

	if err := c.service.DeleteUser(ctx.Request().Context(), req); err != nil {
		return err
	}

	return response.Success(ctx, true)
}

func parseUintParam(value string) (uint, error) {
	if value == "" {
		return 0, appErrors.NewAPIError(400, 40000, "id is required")
	}

	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, appErrors.NewAPIError(400, 40000, "id is invalid")
	}

	return uint(id), nil
}

func parseOptionalInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, appErrors.NewAPIError(400, 40000, "pagination parameter is invalid")
	}

	return parsed, nil
}
