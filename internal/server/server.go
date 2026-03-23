package server

import (
	"context"
	"errors"
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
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
	ctx context.Context,
	log *logger.Logger,
	cfg config.HTTPConfig,
	handlers ...Handler,
) *Server {
	router := registerRoutes(ctx, log, handlers...)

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

func registerRoutes(ctx context.Context, log *logger.Logger, handlers ...Handler) *gin.Engine {
	r := gin.New()
	r.ContextWithFallback = true
	r.Use(gin.Recovery(), RequestContext(ctx, log), gin.Logger())

	r.GET("/_info", func(c *gin.Context) {
		c.Status(http.StatusOK)
	})

	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	for _, h := range handlers {
		h.RegisterRoutes(r)
	}

	return r
}

func (s *Server) Handler() http.Handler {
	return s.server.Handler
}

func (s *Server) Run(ctx context.Context) error {
	s.log.Info(ctx, "starting server",
		zap.String("addr", s.server.Addr),
		zap.String("timeout", s.cfg.Timeout.Server.String()))
	err := s.server.ListenAndServe()

	if errors.Is(err, http.ErrServerClosed) {
		return nil
	}

	return err
}

func (s *Server) Close(ctx context.Context) error {
	closeCtx, cancel := context.WithTimeout(ctx, s.cfg.Timeout.Server)
	defer cancel()

	if err := s.server.Shutdown(closeCtx); err != nil {
		s.log.Warn(closeCtx, "failed to shutdown server", zap.Error(err))

		if closeErr := s.server.Close(); closeErr != nil {
			return fmt.Errorf("shutdown error: %w, close error: %w", err, closeErr)
		}

		return err
	}

	return nil
}
