package httpserver

import (
	"context"
	"net/http"
	"time"

	"github.com/labstack/echo/v5"
)

const (
	_defaultAddr              = ":8080"
	_defaultReadTimeout       = 5 * time.Second
	_defaultReadHeaderTimeout = 5 * time.Second
	_defaultWriteTimeout      = 5 * time.Second
	_defaultIdleTimeout       = 60 * time.Second
	_defaultShutdownTimeout   = 8 * time.Second
)

// Server -.
type Server interface {
	Start() error
	Shutdown() error
	GetAddress() string
}

// serverImpl -.
type serverImpl struct {
	srv *http.Server

	Address           string
	readTimeout       time.Duration
	readHeaderTimeout time.Duration
	writeTimeout      time.Duration
	idleTimeout       time.Duration
	shutdownTimeout   time.Duration
}

// New -.
func New(handler *echo.Echo, opts ...Option) Server {
	s := &serverImpl{
		Address:           _defaultAddr,
		readTimeout:       _defaultReadTimeout,
		readHeaderTimeout: _defaultReadHeaderTimeout,
		writeTimeout:      _defaultWriteTimeout,
		idleTimeout:       _defaultIdleTimeout,
		shutdownTimeout:   _defaultShutdownTimeout,
	}

	// Custom options
	for _, opt := range opts {
		opt(s)
	}

	s.srv = &http.Server{
		Addr:              s.Address,
		Handler:           handler,
		ReadTimeout:       s.readTimeout,
		ReadHeaderTimeout: s.readHeaderTimeout,
		WriteTimeout:      s.writeTimeout,
		IdleTimeout:       s.idleTimeout,
		MaxHeaderBytes:    1 << 20,
	}

	return s
}

// Start -.
func (s *serverImpl) Start() error {
	return s.srv.ListenAndServe()
}

// Shutdown -.
func (s *serverImpl) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()

	return s.srv.Shutdown(ctx)
}

// GetAddress -.
func (s *serverImpl) GetAddress() string {
	return s.Address
}
