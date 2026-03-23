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

// ─── CreateSchedule ───────────────────────────────────────────────────────────

func TestCreateSchedule_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(s *domain.Schedule) bool {
			return s.RoomId == roomId1 &&
				len(s.DaysOfWeek) > 0
		})).
		Return(&domain.Schedule{
			Id:     "sched-1",
			RoomId: roomId1,
		}, nil)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		ctx,
		roomId1,
		[]time.Weekday{time.Monday, time.Wednesday, time.Friday},
		"09:00",
		"18:00",
	)

	require.NoError(t, err)
	assert.NotNil(t, schedule)
	assert.Equal(t, roomId1, schedule.RoomId)
}

func TestCreateSchedule_InvalidStartTime(t *testing.T) {
	t.Parallel()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		context.Background(),
		roomId1,
		[]time.Weekday{time.Monday},
		"invalid-time",
		"18:00",
	)

	require.Error(t, err)
	assert.Nil(t, schedule)
}

func TestCreateSchedule_InvalidEndTime(t *testing.T) {
	t.Parallel()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		context.Background(),
		roomId1,
		[]time.Weekday{time.Monday},
		"09:00",
		"bad-time",
	)

	require.Error(t, err)
	assert.Nil(t, schedule)
}

func TestCreateSchedule_EndTimeBeforeStartTime(t *testing.T) {
	t.Parallel()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		context.Background(),
		roomId1,
		[]time.Weekday{time.Monday},
		"18:00",
		"09:00",
	)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrStartTimeBeforeEndTime))
	assert.Nil(t, schedule)
}

func TestCreateSchedule_DurationTooShort(t *testing.T) {
	t.Parallel()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	// Диапазон меньше 30 минут — не хватает на один слот
	schedule, err := uc.CreateSchedule(
		context.Background(),
		roomId1,
		[]time.Weekday{time.Monday},
		"09:00",
		"09:20",
	)

	require.Error(t, err)
	assert.Nil(t, schedule)
}

func TestCreateSchedule_NoDaysSpecified(t *testing.T) {
	t.Parallel()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		context.Background(),
		roomId1,
		[]time.Weekday{},
		"09:00",
		"18:00",
	)

	require.Error(t, err)
	assert.Nil(t, schedule)
}

func TestCreateSchedule_AlreadyExists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		Create(ctx, mock.Anything).
		Return(nil, domain.ErrScheduleAlreadyExists)

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		ctx,
		roomId1,
		[]time.Weekday{time.Monday},
		"09:00",
		"18:00",
	)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrScheduleAlreadyExists))
	assert.Nil(t, schedule)
}

func TestCreateSchedule_RepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	scheduleRepo := mocks.NewMockScheduleRepository(t)

	scheduleRepo.EXPECT().
		Create(ctx, mock.Anything).
		Return(nil, errors.New("db error"))

	uc := usecase.NewScheduleUseCase(scheduleRepo)
	schedule, err := uc.CreateSchedule(
		ctx,
		roomId1,
		[]time.Weekday{time.Monday},
		"09:00",
		"18:00",
	)

	require.Error(t, err)
	assert.Nil(t, schedule)
}
