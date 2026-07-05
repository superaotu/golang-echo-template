package config

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/caarlos0/env/v11"
	"github.com/joho/godotenv"
)

type (
	// Config -.
	Config interface {
		App() App
		HTTP() HTTP
		Log() Log
		Swagger() Swagger
	}

	// configImpl -.
	configImpl struct {
		AppData     App
		HTTPData    HTTP
		LogData     Log
		SwaggerData Swagger
	}

	// App -.
	App struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
		Env     string `env:"APP_ENV,required"`
	}

	// HTTP -.
	HTTP struct {
		Port         string `env:"HTTP_PORT,required"`
		AllowOrigins string `env:"HTTP_ALLOW_ORIGINS" envDefault:"http://localhost:3000,http://localhost:8080"`
	}

	// Log -.
	Log struct {
		Dir   string `env:"LOG_DIR,required"`
		Level string `env:"LOG_LEVEL,required"`
	}

	// Swagger -.
	Swagger struct {
		Enabled bool `env:"SWAGGER_ENABLED" envDefault:"false"`
	}
)

func (a App) IsDev() bool {
	return a.Env == "development" || a.Env == "debug" || a.Env == "test"
}

// NewConfig returns app config.
func NewConfig() (Config, error) {
	if err := godotenv.Load(); err != nil && !errors.Is(err, os.ErrNotExist) {
		return nil, fmt.Errorf("config error: %w", err)
	}

	cfg := &configImpl{}
	if err := env.Parse(cfg); err != nil {
		return nil, fmt.Errorf("config error: %w", err)
	}

	return cfg, nil
}

func (h HTTP) AllowOriginsList() []string {
	parts := strings.Split(h.AllowOrigins, ",")
	origins := make([]string, 0, len(parts))
	for _, part := range parts {
		if trimmed := strings.TrimSpace(part); trimmed != "" {
			origins = append(origins, trimmed)
		}
	}
	return origins
}

// Implementation of Config methods
func (c *configImpl) App() App         { return c.AppData }
func (c *configImpl) HTTP() HTTP       { return c.HTTPData }
func (c *configImpl) Log() Log         { return c.LogData }
func (c *configImpl) Swagger() Swagger { return c.SwaggerData }
