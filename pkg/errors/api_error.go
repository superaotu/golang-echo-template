package errors

import (
	"errors"
	"fmt"
	"net/http"

	"echo-template/pkg/response"

	"github.com/labstack/echo/v5"
)

// APIError 表示统一的业务错误。
//
// HTTPStatus 用于 HTTP 层返回状态码，
// Code 用于响应体中的业务码。
type APIError struct {
	HTTPStatus int           `json:"-"`
	Code       response.Code `json:"code"`
	Message    string        `json:"message"`
	Err        error         `json:"-"`
}

// Error 实现 error 接口。
func (e *APIError) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %v", e.Message, e.Err)
	}
	return e.Message
}

// Unwrap 返回原始错误，便于 errors.Is / errors.As 使用。
func (e *APIError) Unwrap() error {
	return e.Err
}

// NewAPIError 创建一个统一业务错误。
func NewAPIError(httpStatus int, code response.Code, message string) *APIError {
	return &APIError{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    message,
	}
}

// WrapAPIError 为业务错误包上一层底层错误。
func WrapAPIError(base *APIError, err error) *APIError {
	if err == nil {
		return base
	}
	base.Err = err
	return base
}

// FromError 将任意错误转换为统一业务错误。
func FromError(err error) *APIError {
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		return apiErr
	}

	var httpErr *echo.HTTPError
	if errors.As(err, &httpErr) {
		return NewAPIError(httpErr.Code, codeFromHTTPStatus(httpErr.Code), fmt.Sprint(httpErr.Message))
	}

	// 兼容 Echo v5 中实现了 HTTPStatusCoder 的错误，
	// 例如 echo.ErrNotFound / echo.ErrMethodNotAllowed。
	var statusCoder echo.HTTPStatusCoder
	if errors.As(err, &statusCoder) {
		status := statusCoder.StatusCode()
		return NewAPIError(status, codeFromHTTPStatus(status), http.StatusText(status))
	}

	return WrapAPIError(
		NewAPIError(http.StatusInternalServerError, response.CodeInternalError, "Internal Server Error"),
		err,
	)
}

// codeFromHTTPStatus 根据 HTTP 状态码推导默认业务码。
func codeFromHTTPStatus(status int) response.Code {
	switch status {
	case http.StatusBadRequest:
		return response.CodeBadRequest
	case http.StatusUnauthorized:
		return response.CodeUnauthorized
	case http.StatusForbidden:
		return response.CodeForbidden
	case http.StatusNotFound:
		return response.CodeNotFound
	case http.StatusConflict:
		return response.CodeConflict
	default:
		if status >= http.StatusInternalServerError {
			return response.CodeInternalError
		}
		return response.CodeBadRequest
	}
}

var (
	// ErrBadRequest 表示参数错误。
	ErrBadRequest = NewAPIError(http.StatusBadRequest, response.CodeBadRequest, "Bad Request")

	// ErrUnauthorized 表示未认证。
	ErrUnauthorized = NewAPIError(http.StatusUnauthorized, response.CodeUnauthorized, "Unauthorized")

	// ErrForbidden 表示无权限。
	ErrForbidden = NewAPIError(http.StatusForbidden, response.CodeForbidden, "Forbidden")

	// ErrNotFound 表示资源不存在。
	ErrNotFound = NewAPIError(http.StatusNotFound, response.CodeNotFound, "Resource Not Found")

	// ErrConflict 表示资源冲突。
	ErrConflict = NewAPIError(http.StatusConflict, response.CodeConflict, "Conflict")

	// ErrInternalServerError 表示服务内部错误。
	ErrInternalServerError = NewAPIError(http.StatusInternalServerError, response.CodeInternalError, "Internal Server Error")
)
