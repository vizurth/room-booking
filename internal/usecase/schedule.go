package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

const (
	timeLayout                 = "15:04"
	daysAheadForSlotGeneration = 7
)

type scheduleUseCase struct {
	scheduleRepo  domain.ScheduleRepository
	slotGenerator domain.SlotGenerator
}

func NewScheduleUseCase(scheduleRepo domain.ScheduleRepository, generator domain.SlotGenerator) domain.ScheduleUseCase {
	return &scheduleUseCase{
		scheduleRepo:  scheduleRepo,
		slotGenerator: generator,
	}
}

func (uc *scheduleUseCase) CreateSchedule(ctx context.Context, roomId string, daysOfWeek []time.Weekday, startTime, endTime string) (*domain.Schedule, error) {
	startTimeParsed, err := time.Parse(timeLayout, startTime)
	if err != nil {
		return nil, fmt.Errorf("parse start time: %w", err)
	}

	endTimeParsed, err := time.Parse(timeLayout, endTime)
	if err != nil {
		return nil, fmt.Errorf("parse end time: %w", err)
	}

	if !startTimeParsed.Before(endTimeParsed) {
		return nil, domain.ErrInvalidTimeRange
	}

	schedule := &domain.Schedule{
		Id:         uuid.New().String(),
		RoomId:     roomId,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTimeParsed,
		EndTime:    endTimeParsed,
	}

	schedule.NormalizeDays()

	if err := schedule.Validate(); err != nil {
		return nil, fmt.Errorf("create schedule %w", err)
	}

	createdSchedule, err := uc.scheduleRepo.Create(ctx, schedule)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	if err = uc.slotGenerator.GenerateSlotsForRoom(ctx, createdSchedule.RoomId, daysAheadForSlotGeneration); err != nil {
		return nil, fmt.Errorf("generate slots for room: %w", err)
	}

	return createdSchedule, nil
}
