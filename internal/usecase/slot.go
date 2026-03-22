package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type slotUseCase struct {
	slotRepo     domain.SlotRepository
	scheduleRepo domain.ScheduleRepository
}

func NewSlotUseCase(slotRepo domain.SlotRepository, scheduleRepo domain.ScheduleRepository) domain.SlotUseCase {
	return &slotUseCase{
		slotRepo:     slotRepo,
		scheduleRepo: scheduleRepo,
	}
}

func (uc *slotUseCase) GetAvailableSlots(ctx context.Context, roomId string, date time.Time) ([]*domain.Slot, error) {
	if roomId == "" {
		return nil, domain.ErrRoomIdRequired
	}

	slots, err := uc.slotRepo.GetAvailableByRoomAndTime(ctx, roomId, date)
	if err != nil {
		return nil, fmt.Errorf("get available slots: %w", err)
	}

	var futureSlots []*domain.Slot
	now := time.Now().UTC()

	for _, slot := range slots {
		if slot.StartTime.After(now) {
			futureSlots = append(futureSlots, slot)
		}
	}

	if futureSlots == nil {
		futureSlots = []*domain.Slot{}
	}

	return futureSlots, nil
}

func (uc *slotUseCase) CancelSlot(ctx context.Context, roomId, slotId string) error {
	if roomId == "" || slotId == "" {
		return domain.ErrRoomIdAndSlotIdRequired
	}

	slot, err := uc.slotRepo.GetById(ctx, slotId)
	if err != nil {
		if errors.Is(err, domain.ErrSlotNotFound) {
			return fmt.Errorf("cancel slot: %w", err)
		}

		return fmt.Errorf("cancel slot: %w", err)
	}

	if slot.RoomId != roomId {
		return domain.ErrSlotNotInRoom
	}

	slot.IsAvailable = false

	return uc.slotRepo.Update(ctx, slot)
}

func (uc *slotUseCase) GenerateSlots(ctx context.Context, daysAhead int) error {
	schedules, err := uc.scheduleRepo.GetAll(ctx)
	if err != nil {
		return fmt.Errorf("get schedules: %w", err)
	}

	if len(schedules) == 0 {
		return nil
	}

	var newSlots []*domain.Slot
	now := time.Now().UTC()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	for _, schedule := range schedules {
		daysToCreate := make(map[time.Weekday]struct{})
		for _, day := range schedule.DaysOfWeek {
			daysToCreate[day] = struct{}{}
		}

		newSlots = generateSlotsForSchedule(schedule, startOfToday, now, daysAhead)
	}

	if len(newSlots) > 0 {
		return uc.slotRepo.CreateBulk(ctx, newSlots)
	}

	return nil
}

func (uc *slotUseCase) GenerateSlotsForRoom(ctx context.Context, roomId string, daysAhead int) error {
	schedule, err := uc.scheduleRepo.GetByRoomId(ctx, roomId)
	if err != nil {
		return fmt.Errorf("get schedule for room %s: %w", roomId, err)
	}
	if schedule == nil {
		return nil
	}

	daysToCreate := make(map[time.Weekday]struct{})
	for _, day := range schedule.DaysOfWeek {
		var wd time.Weekday
		if day == 7 {
			wd = 0
		} else {
			wd = day
		}
		daysToCreate[wd] = struct{}{}
	}

	now := time.Now().UTC()
	startOfToday := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC)

	newSlots := generateSlotsForSchedule(schedule, startOfToday, now, daysAhead)

	if len(newSlots) > 0 {
		return uc.slotRepo.CreateBulk(ctx, newSlots)
	}

	return nil
}

func generateSlotsForSchedule(schedule *domain.Schedule, startOfToday, now time.Time, daysAhead int) []*domain.Slot {
	var newSlots []*domain.Slot

	daysToCreate := make(map[time.Weekday]struct{})
	for _, day := range schedule.DaysOfWeek {
		daysToCreate[day] = struct{}{}
	}

	slotDuration := 30 * time.Minute

	for i := 0; i < daysAhead; i++ {
		currentDate := startOfToday.AddDate(0, 0, i)
		currentWeekday := currentDate.Weekday()

		if _, ok := daysToCreate[currentWeekday]; !ok {
			continue
		}

		dayStart := currentDate.Add(
			time.Duration(schedule.StartTime.Hour())*time.Hour +
				time.Duration(schedule.StartTime.Minute())*time.Minute,
		)
		dayEnd := currentDate.Add(
			time.Duration(schedule.EndTime.Hour())*time.Hour +
				time.Duration(schedule.EndTime.Minute())*time.Minute,
		)

		for slotTime := dayStart; slotTime.Before(dayEnd); slotTime = slotTime.Add(slotDuration) {
			if slotTime.Before(now) {
				continue
			}

			newSlots = append(newSlots, &domain.Slot{
				Id:          uuid.New().String(),
				RoomId:      schedule.RoomId,
				StartTime:   slotTime,
				EndTime:     slotTime.Add(slotDuration),
				IsAvailable: true,
			})
		}
	}

	return newSlots
}
