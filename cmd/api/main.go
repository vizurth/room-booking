// @title           Room Booking Service
// @version         1.0
// @description     Сервис бронирования переговорок

// @contact.name    vizurth
// @contact.url     https://github.com/vizurth/test-backend-1-vizurth

// @host      localhost:8080
// @BasePath  /

// @securityDefinitions.apikey BearerAuth
// @in header
// @name Authorization
// @description Введите токен в формате: Bearer {token}

package main

import (
	"context"
	"fmt"
	"os"

	_ "github.com/vizurth/test-backend-1-vizurth/docs" // swagger docs — генерируется командой swag init

	"github.com/vizurth/test-backend-1-vizurth/internal/app"
	"github.com/vizurth/test-backend-1-vizurth/internal/config"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"go.uber.org/zap"
)

func main() {
	log, err := logger.New()
	if err != nil {
		fmt.Fprintf(os.Stderr, "logger: %v\n", err)
		os.Exit(1)
	}
	defer func() {
		if err := log.Sync(); err != nil {
			fmt.Fprintf(os.Stderr, "logger sync: %v\n", err)
		}
	}()

	ctx := logger.With(context.Background(), log)

	cfg, err := config.New()
	if err != nil {
		log.Error(ctx, "failed to load config", zap.Error(err))

		return
	}

	application, err := app.New(ctx, cfg, log)
	if err != nil {
		log.Error(ctx, "failed to initialize application", zap.Error(err))

		return
	}

	if err = application.Run(ctx); err != nil {
		log.Error(ctx, "application run failed", zap.Error(err))

		return
	}
}
