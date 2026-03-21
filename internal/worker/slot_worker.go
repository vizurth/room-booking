package worker

import (
	"context"
	"time"

	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"go.uber.org/zap"
)

type SlotWorker struct {
	generator domain.SlotGenerator
	interval  time.Duration
	daysAhead int
}

func NewSlotWorker(generator domain.SlotGenerator, interval time.Duration, daysAhead int) *SlotWorker {
	return &SlotWorker{
		generator: generator,
		interval:  interval,
		daysAhead: daysAhead,
	}
}

func (w *SlotWorker) Start(ctx context.Context) {
	log := logger.GetLoggerFromCtx(ctx)
	log.Info(ctx, "Starting slot generation worker...")

	w.generateSlots(ctx)

	ticker := time.NewTicker(w.interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			w.generateSlots(ctx)
		case <-ctx.Done():
			log.Info(ctx, "Stopping slot generation worker...")
			return
		}
	}
}

func (w *SlotWorker) generateSlots(ctx context.Context) {
	log := logger.GetLoggerFromCtx(ctx)
	log.Info(ctx, "Generating slots...")

	if err := w.generator.GenerateSlots(ctx, w.daysAhead); err != nil {
		log.Error(ctx, "Error generating slots: ", zap.Error(err))
	} else {
		log.Info(ctx, "Slots generated successfully")
	}
}
