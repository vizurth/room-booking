package main

import (
	"context"
	"os"

	"github.com/vizurth/test-backend-1-vizurth/internal/app"
	"github.com/vizurth/test-backend-1-vizurth/internal/config"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"go.uber.org/zap"
)

func main() {
	ctx := context.Background()
	cfg, err := config.New()

	if err != nil {
		logger.GetLoggerFromCtx(ctx).Fatal(ctx, "failed to load config", zap.Error(err))
	}

	application, err := app.New(ctx, cfg)
	if err != nil {
		logger.GetLoggerFromCtx(ctx).Fatal(ctx, "failed to initialize application", zap.Error(err))
		os.Exit(1)
	}

	err = application.Run(ctx)
	if err != nil {
		logger.GetLoggerFromCtx(ctx).Fatal(ctx, "failed with app", zap.Error(err))
	}
}
