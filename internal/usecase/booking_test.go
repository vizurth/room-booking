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

const (
	slotId1 = "slot-1"
	roomId1 = "room-1"

	userId1 = "user-1"
)

// newTrm возвращает мок TxManager который просто вызывает fn без транзакции.
func newTrm(t *testing.T) *mocks.MockTxManager {
	t.Helper()
	m := mocks.NewMockTxManager(t)
	m.EXPECT().
		Do(mock.Anything, mock.AnythingOfType("func(context.Context) error")).
		RunAndReturn(func(ctx context.Context, fn func(context.Context) error) error {
			return fn(ctx)
		}).
		Maybe()

	return m
}

// ─── CreateBooking ────────────────────────────────────────────────────────────

func TestCreateBooking_EmptySlotId(t *testing.T) {
	t.Parallel()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	booking, err := uc.CreateBooking(context.Background(), userId1, "")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrSlotIdRequired))
	assert.Nil(t, booking)
}

func TestCreateBooking_SlotNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(nil, domain.ErrSlotNotFound)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	booking, err := uc.CreateBooking(ctx, userId1, slotId1)

	require.Error(t, err)
	assert.Nil(t, booking)
}

func TestCreateBooking_SlotAlreadyBooked(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	slot := &domain.Slot{
		Id:          slotId1,
		RoomId:      roomId1,
		StartTime:   time.Now().UTC().Add(2 * time.Hour),
		EndTime:     time.Now().UTC().Add(150 * time.Minute),
		IsAvailable: false,
	}

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(slot, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	booking, err := uc.CreateBooking(ctx, userId1, slotId1)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrSlotAlreadyBooked))
	assert.Nil(t, booking)
}

func TestCreateBooking_SlotInPast(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	slot := &domain.Slot{
		Id:          slotId1,
		RoomId:      roomId1,
		StartTime:   time.Now().UTC().Add(-2 * time.Hour),
		EndTime:     time.Now().UTC().Add(-90 * time.Minute),
		IsAvailable: true,
	}

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(slot, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	booking, err := uc.CreateBooking(ctx, userId1, slotId1)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrSlotInPast))
	assert.Nil(t, booking)
}

func TestCreateBooking_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	slot := &domain.Slot{
		Id:          slotId1,
		RoomId:      roomId1,
		StartTime:   time.Now().UTC().Add(2 * time.Hour),
		EndTime:     time.Now().UTC().Add(150 * time.Minute),
		IsAvailable: true,
	}

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(slot, nil)

	slotRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(s *domain.Slot) bool {
			return s.Id == slotId1 && !s.IsAvailable
		})).
		Return(nil)

	bookingRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(b *domain.Booking) bool {
			return b.SlotId == slotId1 &&
				b.UserId == userId1 &&
				b.Status == domain.BookingStatusActive &&
				b.ConferenceLink == ""
		})).
		Return(nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	booking, err := uc.CreateBooking(ctx, userId1, slotId1)

	require.NoError(t, err)
	assert.NotNil(t, booking)
	assert.Equal(t, slotId1, booking.SlotId)
	assert.Equal(t, userId1, booking.UserId)
	assert.Equal(t, domain.BookingStatusActive, booking.Status)
	assert.Empty(t, booking.ConferenceLink)
}

func TestCreateBookingWithConference_ServiceUnavailable(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)
	conferenceService := mocks.NewMockConferenceService(t)

	slot := &domain.Slot{
		Id:          slotId1,
		RoomId:      roomId1,
		StartTime:   time.Now().UTC().Add(2 * time.Hour),
		EndTime:     time.Now().UTC().Add(150 * time.Minute),
		IsAvailable: true,
	}

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(slot, nil)

	slotRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(s *domain.Slot) bool {
			return !s.IsAvailable
		})).
		Return(nil)

	conferenceService.EXPECT().
		CreateConference(ctx, mock.AnythingOfType("string")).
		Return("", domain.ErrConferenceServiceInvalid)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, conferenceService)
	booking, err := uc.CreateBookingWithConference(ctx, userId1, slotId1)

	require.Error(t, err)
	assert.Nil(t, booking)
}

func TestCreateBookingWithConference_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)
	conferenceService := mocks.NewMockConferenceService(t)

	slot := &domain.Slot{
		Id:          slotId1,
		RoomId:      roomId1,
		StartTime:   time.Now().UTC().Add(2 * time.Hour),
		EndTime:     time.Now().UTC().Add(150 * time.Minute),
		IsAvailable: true,
	}

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(slot, nil)

	slotRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(s *domain.Slot) bool {
			return !s.IsAvailable
		})).
		Return(nil)

	conferenceService.EXPECT().
		CreateConference(ctx, mock.AnythingOfType("string")).
		Return("https://meet.example.com/conf-abc", nil)

	bookingRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(b *domain.Booking) bool {
			return b.SlotId == slotId1 &&
				b.ConferenceLink == "https://meet.example.com/conf-abc"
		})).
		Return(nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, conferenceService)
	booking, err := uc.CreateBookingWithConference(ctx, userId1, slotId1)

	require.NoError(t, err)
	assert.Equal(t, "https://meet.example.com/conf-abc", booking.ConferenceLink)
}

func TestCancelBooking_EmptyBookingId(t *testing.T) {
	t.Parallel()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	err := uc.CancelBooking(context.Background(), userId1, "")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrBookingIdRequired))
}

func TestCancelBooking_BookingNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	bookingRepo.EXPECT().
		GetByID(ctx, "booking-1").
		Return(nil, domain.ErrBookingNotFound)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	err := uc.CancelBooking(ctx, userId1, "booking-1")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrBookingNotFound))
}

func TestCancelBooking_Forbidden(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	booking := &domain.Booking{
		Id:     "booking-1",
		SlotId: slotId1,
		UserId: "other-user",
		Status: domain.BookingStatusActive,
	}

	bookingRepo.EXPECT().
		GetByID(ctx, "booking-1").
		Return(booking, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	err := uc.CancelBooking(ctx, userId1, "booking-1")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrForbidden))
}

func TestCancelBooking_AlreadyCancelled_Idempotent(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	booking := &domain.Booking{
		Id:     "booking-1",
		SlotId: slotId1,
		UserId: userId1,
		Status: domain.BookingStatusCanceled,
	}

	bookingRepo.EXPECT().
		GetByID(ctx, "booking-1").
		Return(booking, nil)

	// bookingRepo.Update и slotRepo.Update НЕ должны вызываться — идемпотентность
	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	err := uc.CancelBooking(ctx, userId1, "booking-1")

	require.NoError(t, err)
}

func TestCancelBooking_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	booking := &domain.Booking{
		Id:     "booking-1",
		SlotId: slotId1,
		UserId: userId1,
		Status: domain.BookingStatusActive,
	}
	slot := &domain.Slot{
		Id:          slotId1,
		RoomId:      roomId1,
		IsAvailable: false,
	}

	bookingRepo.EXPECT().
		GetByID(ctx, "booking-1").
		Return(booking, nil)

	bookingRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(b *domain.Booking) bool {
			return b.Status == "cancelled"
		})).
		Return(nil)

	slotRepo.EXPECT().
		GetById(ctx, slotId1).
		Return(slot, nil)

	slotRepo.EXPECT().
		Update(ctx, mock.MatchedBy(func(s *domain.Slot) bool {
			return s.IsAvailable
		})).
		Return(nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	err := uc.CancelBooking(ctx, userId1, "booking-1")

	require.NoError(t, err)
}

// ─── GetMyBookings ────────────────────────────────────────────────────────────

func TestGetMyBookings_OnlyFutureBookings(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	expectedBookings := []*domain.Booking{
		{Id: "booking-1", UserId: userId1, Status: domain.BookingStatusActive},
	}

	bookingRepo.EXPECT().
		GetFutureByUserID(ctx, userId1, mock.AnythingOfType("time.Time")).
		Return(expectedBookings, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	bookings, err := uc.GetMyBookings(ctx, userId1)

	require.NoError(t, err)
	assert.Len(t, bookings, 1)
}

func TestGetMyBookings_ReturnsEmptySlice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	bookingRepo.EXPECT().
		GetFutureByUserID(ctx, userId1, mock.AnythingOfType("time.Time")).
		Return(nil, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	bookings, err := uc.GetMyBookings(ctx, userId1)

	require.NoError(t, err)
	assert.NotNil(t, bookings)
	assert.Len(t, bookings, 0)
}

// ─── GetAllBookings ───────────────────────────────────────────────────────────

func TestGetAllBookings_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	expected := []*domain.Booking{
		{Id: "b-1"}, {Id: "b-2"},
	}

	bookingRepo.EXPECT().
		GetAll(ctx, 10, 0).
		Return(expected, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	bookings, err := uc.GetAllBookings(ctx, 10, 0)

	require.NoError(t, err)
	assert.Len(t, bookings, 2)
}

func TestGetAllBookings_DefaultLimit(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	// limit=0 → usecase подставляет дефолт 10
	bookingRepo.EXPECT().
		GetAll(ctx, 10, 0).
		Return([]*domain.Booking{}, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	bookings, err := uc.GetAllBookings(ctx, 0, 0)

	require.NoError(t, err)
	assert.NotNil(t, bookings)
}

func TestGetAllBookings_RepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	bookingRepo.EXPECT().
		GetAll(ctx, 10, 0).
		Return(nil, errors.New("db error"))

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	bookings, err := uc.GetAllBookings(ctx, 10, 0)

	require.Error(t, err)
	assert.Nil(t, bookings)
}

// ─── GetTotalCount ────────────────────────────────────────────────────────────

func TestGetTotalCount_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	bookingRepo.EXPECT().
		GetTotalCount(ctx).
		Return(42, nil)

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	count, err := uc.GetTotalCount(ctx)

	require.NoError(t, err)
	assert.Equal(t, 42, count)
}

func TestGetTotalCount_RepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	bookingRepo := mocks.NewMockBookingRepository(t)
	slotRepo := mocks.NewMockSlotRepository(t)
	trm := newTrm(t)

	bookingRepo.EXPECT().
		GetTotalCount(ctx).
		Return(0, errors.New("db error"))

	uc := usecase.NewBookingUseCase(bookingRepo, slotRepo, trm, nil)
	count, err := uc.GetTotalCount(ctx)

	require.Error(t, err)
	assert.Equal(t, 0, count)
}
