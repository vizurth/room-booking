package app

import (
	"context"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/vizurth/test-backend-1-vizurth/internal/config"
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
	genSlotInterval  = 24 * time.Hour
	genSlotDaysAhead = 7
)

type App struct {
	log        *logger.Logger
	repo       *postgres.Repositories
	api        *server.Server
	config     *config.Config
	slotWorker *worker.SlotWorker
}

func New(ctx context.Context, cfg *config.Config) (*App, error) {
	ctx, _, err := logger.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("create logger: %w", err)
	}

	log := logger.GetLoggerFromCtx(ctx)

	repo, trManager, err := repository.NewRepositoryWithTxManager(ctx, cfg.Postgres)

	if err != nil {
		return nil, fmt.Errorf("create repository: %w", err)
	}

	log.Info(ctx, "Database connected and migrated successfully")

	tokenManager := myjwt.NewTokenManager("secret_key", time.Hour)
	userUseCase := usecase.NewUserUseCase(repo.User, tokenManager)
	roomUseCase := usecase.NewRoomUseCase(repo.Room)
	scheduleUseCase := usecase.NewScheduleUseCase(repo.Schedule)
	slotUseCase := usecase.NewSlotUseCase(repo.Slot, repo.Schedule)
	bookingUseCase := usecase.NewBookingUseCase(repo.Booking, repo.Slot, trManager)

	userHandler := handler.NewUserHandler(userUseCase)
	roomHandler := handler.NewRoomHandler(roomUseCase, tokenManager)
	scheduleHandler := handler.NewScheduleHandler(scheduleUseCase, tokenManager)
	slotHandler := handler.NewSlotHandler(slotUseCase, tokenManager)
	bookingHandler := handler.NewBookingHandler(bookingUseCase, tokenManager)

	slotWorker := worker.NewSlotWorker(slotUseCase, genSlotInterval, genSlotDaysAhead)
	api := server.New(log, cfg.Server, userHandler, roomHandler, scheduleHandler, slotHandler, bookingHandler)

	return &App{
		log:        log,
		repo:       repo,
		api:        api,
		config:     cfg,
		slotWorker: slotWorker,
	}, nil
}

func (a *App) Run(ctx context.Context) error {
	defer func() {
		if r := recover(); r != nil {
			a.log.Error(context.Background(), "application panicked and recovered")
			err := a.Shutdown(ctx)
			if err != nil {
				return
			}
		}
	}()

	go a.slotWorker.Start(context.Background())
	a.log.Info(context.Background(), "SlotWorker started")

	a.api.MustRun()

	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)

	<-quit
	a.log.Info(ctx, "shutdown signal received")

	return a.Shutdown(ctx)
}

func (a *App) Shutdown(ctx context.Context) error {
	a.log.Info(ctx, "starting graceful shutdown...")

	a.log.Info(ctx, "closing HTTP server")
	if err := a.api.Close(); err != nil {
		a.log.Error(ctx, "failed to close HTTP server", zap.Error(err))
	}
	a.log.Info(ctx, "HTTP server shutdown successfully")
	a.log.Info(ctx, "closing database connection pool")
	a.repo.Close()

	a.log.Info(ctx, "database pool closed successfully")

	a.log.Info(ctx, "graceful shutdown completed")

	return nil
}
