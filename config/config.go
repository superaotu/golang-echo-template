package config

import (
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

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
		Health() Health
	}

	// configImpl -.
	configImpl struct {
		AppData     App
		HTTPData    HTTP
		LogData     Log
		SwaggerData Swagger
		HealthData  Health
	}

	// App -.
	App struct {
		Name    string `env:"APP_NAME,required"`
		Version string `env:"APP_VERSION,required"`
		Env     string `env:"APP_ENV,required"`
	}

	// HTTP -.
	HTTP struct {
		Port              string        `env:"HTTP_PORT,required"`
		AllowOrigins      string        `env:"HTTP_ALLOW_ORIGINS" envDefault:"http://localhost:3000,http://localhost:8080"`
		ReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"15s"`
		ReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" envDefault:"5s"`
		WriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"15s"`
		IdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
		RequestTimeout    time.Duration `env:"HTTP_REQUEST_TIMEOUT" envDefault:"15s"`
		ShutdownTimeout   time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`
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

	// Health -.
	Health struct {
		// RequireDependencies 为 true 时，依赖被显式关闭会让 /ready 返回未就绪。
		RequireDependencies bool `env:"READY_REQUIRE_DEPENDENCIES" envDefault:"false"`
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
func (c *configImpl) Health() Health   { return c.HealthData }
