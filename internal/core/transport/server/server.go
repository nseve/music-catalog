package server

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/nseve/music-catalog/internal/core/transport/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
)

type Server struct {
	mux         *http.ServeMux
	config      Config
	log         *slog.Logger
	middlewares []middleware.Middleware
}

func New(config Config, log *slog.Logger, mws ...middleware.Middleware) *Server {
	return &Server{
		mux:         http.NewServeMux(),
		config:      config,
		log:         log,
		middlewares: mws,
	}
}

func (s *Server) RegisterAPIRouters(routers ...*APIVersionRouter) {
	for _, router := range routers {
		prefix := "/api/" + string(router.apiVersion)
		s.mux.Handle(prefix+"/", http.StripPrefix(prefix, router))
	}
}

func (s *Server) RegisterSwagger() {
	s.mux.Handle("GET /swagger/", httpSwagger.WrapHandler)
}

func (s *Server) Run(ctx context.Context) error {
	mux := middleware.ChainMiddleware(s.mux, s.middlewares...)

	server := &http.Server{
		Addr:    s.config.Addr,
		Handler: mux,
	}

	ch := make(chan error, 1)

	go func() {
		defer close(ch)
		s.log.Info("start HTTP server", slog.String("addr", s.config.Addr))
		ch <- server.ListenAndServe()
	}()

	select {
	case err := <-ch:
		if !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("listen and serve HTTP: %w", err)
		}
	case <-ctx.Done():
		s.log.Info("shutting down HTTP server...")

		shutdownCtx, cancel := context.WithTimeout(
			context.Background(),
			s.config.ShutdownTimeout,
		)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			_ = server.Close()
			return fmt.Errorf("shutdown HTTP server: %w", err)
		}

		s.log.Info("HTTP server stopped")
	}

	return nil
}
