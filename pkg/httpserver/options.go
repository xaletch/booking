package httpserver

import (
	"booking-api/pkg/logger"
	"time"
)

type Option func(*Server)

func Port(port string) Option {
	return func(s *Server) {
		s.srv.Addr = ":" + port
	}
}

func ReadTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.srv.ReadTimeout = timeout
	}
}

func WriteTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.srv.WriteTimeout = timeout
	}
}

func ShutdownTimeout(timeout time.Duration) Option {
	return func(s *Server) {
		s.shutdownTimeout = timeout
	}
}

func WithLogger(log logger.Interface) Option {
	return func(s *Server) {
		s.logger = log
	}
}
