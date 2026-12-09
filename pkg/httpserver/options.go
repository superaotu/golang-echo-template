package httpserver

import "time"

// Option -.
type Option func(*serverImpl)

// Port -.
func Port(port string) Option {
	return func(s *serverImpl) {
		s.Address = ":" + port
	}
}

// ReadTimeout -.
func ReadTimeout(timeout time.Duration) Option {
	return func(s *serverImpl) {
		s.readTimeout = timeout
	}
}

// ReadHeaderTimeout -.
func ReadHeaderTimeout(timeout time.Duration) Option {
	return func(s *serverImpl) {
		s.readHeaderTimeout = timeout
	}
}

// WriteTimeout -.
func WriteTimeout(timeout time.Duration) Option {
	return func(s *serverImpl) {
		s.writeTimeout = timeout
	}
}

// IdleTimeout -.
func IdleTimeout(timeout time.Duration) Option {
	return func(s *serverImpl) {
		s.idleTimeout = timeout
	}
}

// ShutdownTimeout -.
func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *serverImpl) {
		s.shutdownTimeout = timeout
	}
}
