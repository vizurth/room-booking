package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/vizurth/test-backend-1-vizurth/internal/config"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"go.uber.org/zap"
)

type Handler interface {
	RegisterRoutes(r gin.IRouter)
}
type Server struct {
	server *http.Server
	cfg    config.HTTPConfig
	router gin.IRouter
	log    *logger.Logger
}

func New(
	log *logger.Logger,
	cfg config.HTTPConfig,
	handlers ...Handler,
) *Server {
	router := registerRoutes(handlers...)

	return &Server{
		server: &http.Server{
			Addr:         cfg.GetAddr(),
			ReadTimeout:  cfg.Timeout.Read,
			WriteTimeout: cfg.Timeout.Write,
			IdleTimeout:  cfg.Timeout.Idle,
			Handler:      router,
		},
		router: router,
		cfg:    cfg,
		log:    log,
	}
}

func registerRoutes(handlers ...Handler) *gin.Engine {
	r := gin.New()
	r.Use(gin.Recovery())

	for _, handler := range handlers {
		handler.RegisterRoutes(r)
	}

	return r
}

func (s *Server) MustRun() {
	if err := s.Run(); err != nil {
		s.log.Error(context.Background(), "failed to run server", zap.Error(err))
	}
}
func (s *Server) Run() error {
	s.log.Info(context.Background(), "starting server",
		zap.String("addr", s.server.Addr),
		zap.String("timeout", s.cfg.Timeout.Server.String()))
	err := s.server.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}
func (s *Server) Close() error {
	ctx, cancel := context.WithTimeout(context.Background(), s.cfg.Timeout.Server)
	defer cancel()

	if err := s.server.Shutdown(ctx); err != nil {
		s.log.Warn(ctx, "failed to shutdown server", zap.Error(err))

		if closeErr := s.server.Close(); closeErr != nil {
			return fmt.Errorf("shutdown error: %w, close error: %w", err, closeErr)
		}

		return err
	}

	return nil
}
