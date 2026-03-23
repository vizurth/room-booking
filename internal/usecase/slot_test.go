package usecase_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/usecase"
	"github.com/vizurth/test-backend-1-vizurth/mocks"
)

// ─── GetAvailableSlots ────────────────────────────────────────────────────────

func TestGetAvailableSlots_EmptyRoomId(t *testing.T) {
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	slots, err := uc.GetAvailableSlots(context.Background(), "", time.Now())

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrRoomIdRequired))
	assert.Nil(t, slots)
}

func TestGetAvailableSlots_RepoError(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)
	date := time.Now().UTC()

	slotRepo.EXPECT().
		GetAvailableByRoomAndTime(ctx, "room-1", date).
		Return(nil, errors.New("db error"))

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	slots, err := uc.GetAvailableSlots(ctx, "room-1", date)

	require.Error(t, err)
	assert.Nil(t, slots)
}

func TestGetAvailableSlots_FiltersPastSlots(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)
	date := time.Now().UTC()
	now := time.Now().UTC()

	pastSlot := &domain.Slot{
		Id:          "slot-past",
		RoomId:      "room-1",
		StartTime:   now.Add(-2 * time.Hour),
		EndTime:     now.Add(-90 * time.Minute),
		IsAvailable: true,
	}
	futureSlot := &domain.Slot{
		Id:          "slot-future",
		RoomId:      "room-1",
		StartTime:   now.Add(2 * time.Hour),
		EndTime:     now.Add(150 * time.Minute),
		IsAvailable: true,
	}

	slotRepo.EXPECT().
		GetAvailableByRoomAndTime(ctx, "room-1", date).
		Return([]*domain.Slot{pastSlot, futureSlot}, nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	slots, err := uc.GetAvailableSlots(ctx, "room-1", date)

	require.NoError(t, err)
	assert.Len(t, slots, 1)
	assert.Equal(t, "slot-future", slots[0].Id)
}

func TestGetAvailableSlots_EmptyResult(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)
	date := time.Now().UTC()

	slotRepo.EXPECT().
		GetAvailableByRoomAndTime(ctx, "room-1", date).
		Return([]*domain.Slot{}, nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	slots, err := uc.GetAvailableSlots(ctx, "room-1", date)

	require.NoError(t, err)
	// Должен вернуть пустой слайс, не nil
	assert.NotNil(t, slots)
	assert.Len(t, slots, 0)
}

// ─── CancelSlot ───────────────────────────────────────────────────────────────

func TestCancelSlot_EmptyIds(t *testing.T) {
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)

	err := uc.CancelSlot(context.Background(), "", "slot-1")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrRoomIdAndSlotIdRequired))

	err = uc.CancelSlot(context.Background(), "room-1", "")
	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrRoomIdAndSlotIdRequired))
}

func TestCancelSlot_SlotNotFound(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	slotRepo.EXPECT().
		GetById(ctx, "slot-1").
		Return(nil, domain.ErrSlotNotFound)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.CancelSlot(ctx, "room-1", "slot-1")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrSlotNotFound))
}

func TestCancelSlot_SlotNotInRoom(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	slot := &domain.Slot{
		Id:     "slot-1",
		RoomId: "other-room",
	}

	slotRepo.EXPECT().
		GetById(ctx, "slot-1").
		Return(slot, nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.CancelSlot(ctx, "room-1", "slot-1")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrSlotNotInRoom))
}

func TestCancelSlot_Success(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	slot := &domain.Slot{
		Id:          "slot-1",
		RoomId:      "room-1",
		IsAvailable: true,
	}

	slotRepo.EXPECT().
		GetById(ctx, "slot-1").
		Return(slot, nil)

	slotRepo.EXPECT().
		Update(ctx, slot).
		Return(nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.CancelSlot(ctx, "room-1", "slot-1")

	require.NoError(t, err)
	assert.False(t, slot.IsAvailable)
}

// ─── GenerateSlots ────────────────────────────────────────────────────────────

func TestGenerateSlots_NoSchedules(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		GetAll(ctx).
		Return([]*domain.Schedule{}, nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.GenerateSlots(ctx, 7)

	require.NoError(t, err)
}

func TestGenerateSlots_RepoError(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		GetAll(ctx).
		Return(nil, errors.New("db error"))

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.GenerateSlots(ctx, 7)

	require.Error(t, err)
}

func TestGenerateSlots_CreatesSlots(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	// Расписание на все дни недели — гарантированно попадут слоты
	allDays := []time.Weekday{
		time.Sunday, time.Monday, time.Tuesday, time.Wednesday,
		time.Thursday, time.Friday, time.Saturday,
	}

	schedule := &domain.Schedule{
		Id:         "sched-1",
		RoomId:     "room-1",
		DaysOfWeek: allDays,
		StartTime:  time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:    time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC), // 2 слота по 30 мин
	}

	scheduleRepo.EXPECT().
		GetAll(ctx).
		Return([]*domain.Schedule{schedule}, nil)

	slotRepo.EXPECT().
		CreateBulk(ctx, mock.MatchedBy(func(slots []*domain.Slot) bool {
			return len(slots) > 0
		})).
		Return(nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.GenerateSlots(ctx, 7)

	require.NoError(t, err)
}

// ─── GenerateSlotsForRoom ─────────────────────────────────────────────────────

func TestGenerateSlotsForRoom_NoSchedule(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		GetByRoomId(ctx, "room-1").
		Return(nil, nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.GenerateSlotsForRoom(ctx, "room-1", 7)

	require.NoError(t, err)
}

func TestGenerateSlotsForRoom_RepoError(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		GetByRoomId(ctx, "room-1").
		Return(nil, errors.New("db error"))

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.GenerateSlotsForRoom(ctx, "room-1", 7)

	require.Error(t, err)
}

func TestGenerateSlotsForRoom_CreatesSlots(t *testing.T) {
	ctx := context.Background()
	slotRepo := mocks.NewMockSlotRepository(t)
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	allDays := []time.Weekday{
		time.Sunday, time.Monday, time.Tuesday, time.Wednesday,
		time.Thursday, time.Friday, time.Saturday,
	}

	schedule := &domain.Schedule{
		Id:         "sched-1",
		RoomId:     "room-1",
		DaysOfWeek: allDays,
		StartTime:  time.Date(0, 1, 1, 9, 0, 0, 0, time.UTC),
		EndTime:    time.Date(0, 1, 1, 10, 0, 0, 0, time.UTC),
	}

	scheduleRepo.EXPECT().
		GetByRoomId(ctx, "room-1").
		Return(schedule, nil)

	slotRepo.EXPECT().
		CreateBulk(ctx, mock.MatchedBy(func(slots []*domain.Slot) bool {
			return len(slots) > 0
		})).
		Return(nil)

	uc := usecase.NewSlotUseCase(slotRepo, scheduleRepo)
	err := uc.GenerateSlotsForRoom(ctx, "room-1", 7)

	require.NoError(t, err)
}
