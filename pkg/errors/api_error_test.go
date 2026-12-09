package errors

import (
	"errors"
	"net/http"
	"testing"

	"echo-template/pkg/response"
	"github.com/labstack/echo/v5"
)

func TestFromError_WithEchoHTTPError(t *testing.T) {
	err := echo.NewHTTPError(http.StatusBadRequest, "bad payload")

	got := FromError(err)

	if got.HTTPStatus != http.StatusBadRequest {
		t.Fatalf("expected http status %d, got %d", http.StatusBadRequest, got.HTTPStatus)
	}

	if got.Code != response.CodeBadRequest {
		t.Fatalf("expected business code %d, got %d", response.CodeBadRequest, got.Code)
	}

	if got.Message != "bad payload" {
		t.Fatalf("expected message %q, got %q", "bad payload", got.Message)
	}
}

func TestFromError_WithEchoNotFound(t *testing.T) {
	got := FromError(echo.ErrNotFound)

	if got.HTTPStatus != http.StatusNotFound {
		t.Fatalf("expected http status %d, got %d", http.StatusNotFound, got.HTTPStatus)
	}

	if got.Code != response.CodeNotFound {
		t.Fatalf("expected business code %d, got %d", response.CodeNotFound, got.Code)
	}

	if got.Message != http.StatusText(http.StatusNotFound) {
		t.Fatalf("expected message %q, got %q", http.StatusText(http.StatusNotFound), got.Message)
	}
}

func TestWrapAPIError_DoesNotMutateSentinel(t *testing.T) {
	cause := errors.New("bad json")
	wrapped := WrapAPIError(ErrBadRequest, cause)

	if ErrBadRequest.Err != nil {
		t.Fatal("sentinel error was mutated")
	}
	if wrapped == ErrBadRequest {
		t.Fatal("expected a cloned error")
	}
	if !errors.Is(wrapped, cause) {
		t.Fatal("expected wrapped error to unwrap to the cause")
	}
	if wrapped.HTTPStatus != ErrBadRequest.HTTPStatus || wrapped.Code != ErrBadRequest.Code {
		t.Fatalf("clone changed public fields: %+v", wrapped)
	}
}

func TestFromError_ServiceUnavailable(t *testing.T) {
	got := FromError(echo.NewHTTPError(http.StatusServiceUnavailable, "not ready"))

	if got.HTTPStatus != http.StatusServiceUnavailable {
		t.Fatalf("expected http status %d, got %d", http.StatusServiceUnavailable, got.HTTPStatus)
	}
	if got.Code != response.CodeServiceUnavailable {
		t.Fatalf("expected business code %d, got %d", response.CodeServiceUnavailable, got.Code)
	}
}
