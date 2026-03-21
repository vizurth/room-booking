package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type scheduleUseCase struct {
	scheduleRepo domain.ScheduleRepository
}

func NewScheduleUseCase(scheduleRepo domain.ScheduleRepository) domain.ScheduleUseCase {
	return &scheduleUseCase{
		scheduleRepo: scheduleRepo,
	}
}

func (uc *scheduleUseCase) CreateSchedule(ctx context.Context, roomId string, daysOfWeek []time.Weekday, startTime, endTime time.Time) (*domain.Schedule, error) {
	schedule := &domain.Schedule{
		Id:         uuid.New().String(),
		RoomId:     roomId,
		DaysOfWeek: daysOfWeek,
		StartTime:  startTime,
		EndTime:    endTime,
	}

	if err := schedule.Validate(); err != nil {
		return nil, fmt.Errorf("create schedule %w", err)
	}

	uniqueDays := make(map[time.Weekday]struct{})
	for _, day := range daysOfWeek {
		uniqueDays[day] = struct{}{}
	}

	schedule.DaysOfWeek = make([]time.Weekday, 0, len(uniqueDays))
	for day := range uniqueDays {
		schedule.DaysOfWeek = append(schedule.DaysOfWeek, day+1)
	}

	createdSchedule, err := uc.scheduleRepo.Create(ctx, schedule)
	if err != nil {
		return nil, fmt.Errorf("create schedule: %w", err)
	}

	return createdSchedule, nil
}
