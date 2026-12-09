package user

import (
	"net/http"
	"strconv"

	appErrors "echo-template/pkg/errors"
	"echo-template/pkg/response"

	"github.com/labstack/echo/v5"
)

// Controller 是用户模块控制器。
type Controller struct {
	service *Service
}

func NewController(service *Service) *Controller {
	return &Controller{service: service}
}

// GetUserInfo godoc
// @Summary      Get user
// @Tags         User
// @Produce      json
// @Param        id query int true "User ID"
// @Success      200 {object} response.APIResponse
// @Router       /user/getUserInfo [get]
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

// GetUserList godoc
// @Summary      List users
// @Tags         User
// @Produce      json
// @Param        page query int false "Page number"
// @Param        pageSize query int false "Page size"
// @Param        keyword query string false "username, nickname, mobile, or email"
// @Param        status query int false "1 active, 2 disabled, 3 deleted"
// @Success      200 {object} response.APIResponse
// @Router       /user/getUserList [get]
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
		value, err := strconv.ParseInt(rawStatus, 10, 8)
		if err != nil {
			return appErrors.NewAPIError(http.StatusBadRequest, response.CodeBadRequest, "status is invalid")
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

// CreateUser godoc
// @Summary      Create user
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body CreateUserRequest true "user"
// @Success      200 {object} response.APIResponse
// @Router       /user/createUser [post]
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

// UpdateUserInfo godoc
// @Summary      Update user profile
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body UpdateUserInfoRequest true "user"
// @Success      200 {object} response.APIResponse
// @Router       /user/updateUserInfo [post]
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

// UpdateUserStatus godoc
// @Summary      Update user status
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body UpdateUserStatusRequest true "status"
// @Success      200 {object} response.APIResponse
// @Router       /user/updateUserStatus [post]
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

// ResetUserPassword godoc
// @Summary      Reset user password
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body ResetUserPasswordRequest true "password"
// @Success      200 {object} response.APIResponse
// @Router       /user/resetUserPassword [post]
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

// DeleteUser godoc
// @Summary      Soft delete user
// @Tags         User
// @Accept       json
// @Produce      json
// @Param        request body DeleteUserRequest true "user id"
// @Success      200 {object} response.APIResponse
// @Router       /user/deleteUser [post]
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
		return 0, appErrors.NewAPIError(http.StatusBadRequest, response.CodeBadRequest, "id is required")
	}

	id, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, appErrors.NewAPIError(http.StatusBadRequest, response.CodeBadRequest, "id is invalid")
	}

	return uint(id), nil
}

func parseOptionalInt(value string, defaultValue int) (int, error) {
	if value == "" {
		return defaultValue, nil
	}

	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, appErrors.NewAPIError(http.StatusBadRequest, response.CodeBadRequest, "pagination parameter is invalid")
	}

	return parsed, nil
}
