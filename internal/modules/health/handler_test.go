package health

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	pkgdb "echo-template/pkg/gorm"
	"echo-template/pkg/logger"
	pkgredis "echo-template/pkg/redis"

	"github.com/labstack/echo/v5"
)

func TestReady_DisabledDependencies(t *testing.T) {
	db, err := pkgdb.NewClient(pkgdb.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	redisClient, err := pkgredis.NewClient(pkgredis.Config{})
	if err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(false, db, redisClient, logger.New("", "error"))
	e := echo.New()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	if err := handler.Ready(e.NewContext(req, rec)); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusOK, rec.Code, rec.Body.String())
	}
}

func TestReady_StrictRequiresDependencies(t *testing.T) {
	db, err := pkgdb.NewClient(pkgdb.Config{}, nil)
	if err != nil {
		t.Fatal(err)
	}
	redisClient, err := pkgredis.NewClient(pkgredis.Config{})
	if err != nil {
		t.Fatal(err)
	}

	handler := NewHandler(true, db, redisClient, logger.New("", "error"))
	e := echo.New()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/ready", nil)
	rec := httptest.NewRecorder()

	if err := handler.Ready(e.NewContext(req, rec)); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected status %d, got %d body=%s", http.StatusServiceUnavailable, rec.Code, rec.Body.String())
	}
}

func TestLive(t *testing.T) {
	handler := NewHandler(false, nil, nil, logger.New("", "error"))
	e := echo.New()
	req := httptest.NewRequestWithContext(context.Background(), http.MethodGet, "/health", nil)
	rec := httptest.NewRecorder()

	if err := handler.Live(e.NewContext(req, rec)); err != nil {
		t.Fatal(err)
	}
	if rec.Code != http.StatusOK {
		t.Fatalf("expected status %d, got %d", http.StatusOK, rec.Code)
	}
}
