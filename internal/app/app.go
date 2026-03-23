package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vizurth/test-backend-1-vizurth/internal/conference"
	"github.com/vizurth/test-backend-1-vizurth/internal/config"
	"github.com/vizurth/test-backend-1-vizurth/internal/hash"
	myjwt "github.com/vizurth/test-backend-1-vizurth/internal/jwt"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository/postgres"
	"github.com/vizurth/test-backend-1-vizurth/internal/server"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/handler"
	"github.com/vizurth/test-backend-1-vizurth/internal/usecase"
	"github.com/vizurth/test-backend-1-vizurth/internal/worker"
	"go.uber.org/zap"
)

const (
	genSlotInterval              = 24 * time.Hour
	genSlotDaysAhead             = 7
	conferenceServiceFailureRate = 0.1
	conferenceServiceLatency     = time.Millisecond * 10
	jwtSecretKey                 = "secret_key"
	jwtTokenDuration             = time.Hour
)

type App struct {
	log        *logger.Logger
	repo       *postgres.Repositories
	api        *server.Server
	config     *config.Config
	slotWorker *worker.SlotWorker
}

func New(ctx context.Context, cfg *config.Config, log *logger.Logger) (*App, error) {
	ctx = logger.With(ctx, log)

	repo, trManager, err := repository.NewRepositoryWithTxManager(ctx, cfg.Postgres)
	if err != nil {
		return nil, fmt.Errorf("create repository: %w", err)
	}

	log.Info(ctx, "Database connected and migrated successfully")

	tokenManager := myjwt.NewTokenManager(jwtSecretKey, jwtTokenDuration)
	hasher := hash.NewBcryptHasher()

	conferenceService := conference.NewMockConferenceService(conferenceServiceFailureRate, conferenceServiceLatency) //

	userUseCase := usecase.NewUserUseCase(repo.User, tokenManager, hasher)
	roomUseCase := usecase.NewRoomUseCase(repo.Room)
	scheduleUseCase := usecase.NewScheduleUseCase(repo.Schedule)
	slotUseCase := usecase.NewSlotUseCase(repo.Slot, repo.Schedule)
	bookingUseCase := usecase.NewBookingUseCase(repo.Booking, repo.Slot, trManager, conferenceService)

	userHandler := handler.NewUserHandler(userUseCase)
	roomHandler := handler.NewRoomHandler(roomUseCase, tokenManager)
	scheduleHandler := handler.NewScheduleHandler(scheduleUseCase, slotUseCase, tokenManager)
	slotHandler := handler.NewSlotHandler(slotUseCase, tokenManager)
	bookingHandler := handler.NewBookingHandler(bookingUseCase, tokenManager)

	slotWorker := worker.NewSlotWorker(slotUseCase, genSlotInterval, genSlotDaysAhead)
	api := server.New(ctx, log, cfg.Server, userHandler, roomHandler, scheduleHandler, slotHandler, bookingHandler)

	return &App{
		log:        log,
		repo:       repo,
		api:        api,
		config:     cfg,
		slotWorker: slotWorker,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	defer func(ctx context.Context) {
		if recover() != nil {
			a.log.Error(ctx, "application panicked and recovered")
			if err := a.Shutdown(ctx); err != nil {
				a.log.Error(ctx, "error during shutdown after panic", zap.Error(err))
			}
			os.Exit(1)
		}
	}(ctx)

	workerCtx := logger.With(ctx, a.log)
	go a.slotWorker.Start(workerCtx)

	errCh := make(chan error, 1)
	go func(ctx context.Context) {
		select {
		case <-ctx.Done():
			a.log.Info(ctx, "server context cancelled, stopping server...")

			return
		case errCh <- a.api.Run(ctx):
			if err := <-errCh; err != nil {
				a.log.Error(ctx, "server stopped with error", zap.Error(err))
			} else {
				a.log.Info(ctx, "server stopped gracefully")
			}
		}
	}(ctx)

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	select {
	case <-quit:
		a.log.Info(ctx, "shutdown signal received")
	case err := <-errCh:
		if err != nil {
			a.log.Error(ctx, "server stopped with error", zap.Error(err))
			if err = a.Shutdown(ctx); err != nil {
				a.log.Error(ctx, "error during shutdown after server error", zap.Error(err))
			}

			return err
		}
		if err = a.Shutdown(ctx); err != nil {
			a.log.Error(ctx, "error during shutdown after server stopped", zap.Error(err))
		}

		return nil
	}

	return a.Shutdown(ctx)
}

func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info(ctx, "starting graceful shutdown...")

	a.log.Info(ctx, "closing HTTP server")
	if err := a.api.Close(ctx); err != nil {
		a.log.Error(ctx, "failed to close HTTP server", zap.Error(err))
	}
	a.log.Info(ctx, "HTTP server shutdown successfully")

	a.log.Info(ctx, "closing database connection pool")
	a.repo.Close()
	a.log.Info(ctx, "database pool closed successfully")

	a.log.Info(ctx, "graceful shutdown completed")

	return nil
}
