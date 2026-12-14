package httpserver

import (
	"booking-api/pkg/logger"
	"context"
	"errors"
	"net"
	"net/http"
	"time"
)

const (
	_defaultAddr              = ":80"
	_defaultReadHeaderTimeout = 5 * time.Second
	_defaultReadTimeout       = 5 * time.Second
	_defaultWriteTimeout      = 10 * time.Second
	_defaultIdleTimeout       = 60 * time.Second
	_defaultShutdownTimeout   = 10 * time.Second
)

type Server struct {
	srv             *http.Server
	notify          chan error
	shutdownTimeout time.Duration

	logger logger.Interface
}

func New(handler http.Handler, opts ...Option) *Server {
	s := &Server{
		srv: &http.Server{
			Addr:              _defaultAddr,
			Handler:           handler,
			ReadHeaderTimeout: _defaultReadHeaderTimeout,
			ReadTimeout:       _defaultReadTimeout,
			WriteTimeout:      _defaultWriteTimeout,
			IdleTimeout:       _defaultIdleTimeout,
		},
		notify:          make(chan error, 1),
		shutdownTimeout: _defaultShutdownTimeout,
	}

	for _, opt := range opts {
		opt(s)
	}

	return s
}

func (s *Server) Start() error {
	ln, err := net.Listen("tcp", s.srv.Addr)
	if err != nil {
		return err
	}
	go func() {
		err := s.srv.Serve(ln)
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			s.notify <- err
		}
	}()

	return nil
}

func (s *Server) Notify() <-chan error { return s.notify }

func (s *Server) Shutdown() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.shutdownTimeout)
	defer cancel()
	return s.srv.Shutdown(ctx)
}
