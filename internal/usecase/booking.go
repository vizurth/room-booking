package usecase

import (
	"context"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type TxManager interface {
	Do(ctx context.Context, fn func(context.Context) error) error
}

type bookingUseCase struct {
	bookingRepo       domain.BookingRepository
	slotRepo          domain.SlotRepository
	trmManager        TxManager
	conferenceService domain.ConferenceService
}

func NewBookingUseCase(bookingRepo domain.BookingRepository, slotRepo domain.SlotRepository, trmManager TxManager, service domain.ConferenceService) domain.BookingUseCase {
	return &bookingUseCase{
		bookingRepo:       bookingRepo,
		slotRepo:          slotRepo,
		trmManager:        trmManager,
		conferenceService: service,
	}
}

func (uc *bookingUseCase) CreateBooking(ctx context.Context, userId, slotId string) (*domain.Booking, error) {
	return uc.createBookingInternal(ctx, userId, slotId, false)
}

func (uc *bookingUseCase) CreateBookingWithConference(ctx context.Context, userId, slotId string) (*domain.Booking, error) {
	return uc.createBookingInternal(ctx, userId, slotId, true)
}

func (uc *bookingUseCase) CancelBooking(ctx context.Context, userID, bookingID string) error {
	if bookingID == "" {
		return domain.ErrBookingIdRequired
	}

	err := uc.trmManager.Do(ctx, func(txCtx context.Context) error {
		booking, err := uc.bookingRepo.GetByID(txCtx, bookingID)
		if err != nil {
			return fmt.Errorf("cancel booking: %w", err)
		}

		if booking.UserId != userID {
			return domain.ErrForbidden
		}

		if booking.Status == "cancelled" {
			return nil
		}

		booking.Status = "cancelled"
		if err = uc.bookingRepo.Update(txCtx, booking); err != nil {
			return fmt.Errorf("cancel booking: %w", err)
		}

		slot, err := uc.slotRepo.GetById(txCtx, booking.SlotId)
		if err != nil {
			return fmt.Errorf("cancel booking: %w", err)
		}

		slot.IsAvailable = true
		if err = uc.slotRepo.Update(txCtx, slot); err != nil {
			return fmt.Errorf("cancel booking: %w", err)
		}

		return nil
	})

	if err != nil {
		return fmt.Errorf("cancel booking: %w", err)
	}

	return nil
}

func (uc *bookingUseCase) GetMyBookings(ctx context.Context, userID string) ([]*domain.Booking, error) {
	now := time.Now().UTC()
	bookings, err := uc.bookingRepo.GetFutureByUserID(ctx, userID, now)
	if err != nil {
		return nil, fmt.Errorf("get future bookings: %w", err)
	}

	if bookings == nil {
		bookings = []*domain.Booking{}
	}

	return bookings, nil
}

func (uc *bookingUseCase) GetAllBookings(ctx context.Context, limit, offset int) ([]*domain.Booking, error) {
	if limit <= 0 {
		limit = 10
	}
	if offset < 0 {
		offset = 0
	}

	bookings, err := uc.bookingRepo.GetAll(ctx, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("get all bookings: %w", err)
	}

	if bookings == nil {
		bookings = []*domain.Booking{}
	}

	return bookings, nil
}

func (uc *bookingUseCase) GetTotalCount(ctx context.Context) (int, error) {
	count, err := uc.bookingRepo.GetTotalCount(ctx)
	if err != nil {
		return 0, fmt.Errorf("get total count: %w", err)
	}

	return count, nil
}

func (uc *bookingUseCase) createBookingInternal(ctx context.Context, userId, slotId string, withConferenceLink bool) (*domain.Booking, error) {
	if slotId == "" {
		return nil, domain.ErrSlotIdRequired
	}

	var createdBooking *domain.Booking

	err := uc.trmManager.Do(ctx, func(ctx context.Context) error {
		slot, err := uc.slotRepo.GetById(ctx, slotId)
		if err != nil {
			return fmt.Errorf("create booking: %w", err)
		}

		if !slot.IsAvailable {
			return domain.ErrSlotAlreadyBooked
		}

		if slot.StartTime.Before(time.Now().UTC()) {
			return domain.ErrSlotInPast
		}

		slot.IsAvailable = false
		if err = uc.slotRepo.Update(ctx, slot); err != nil {
			return fmt.Errorf("create booking: %w", err)
		}

		var conferenceLink string
		bookingId := uuid.New().String()
		// TODO: call external service to create conference and get link
		if withConferenceLink {
			link, err := uc.conferenceService.CreateConference(ctx, bookingId)
			if err != nil {
				return fmt.Errorf("create booking: conference service: %w", err)
			}
			conferenceLink = link
		}

		booking := &domain.Booking{
			Id:             uuid.New().String(),
			SlotId:         slotId,
			UserId:         userId,
			Status:         domain.BookingStatusActive,
			ConferenceLink: conferenceLink,
			CreatedAt:      time.Now().UTC(),
		}

		if err = uc.bookingRepo.Create(ctx, booking); err != nil {
			return fmt.Errorf("create booking: %w", err)
		}

		createdBooking = booking

		return nil
	})

	if err != nil {
		return nil, fmt.Errorf("create booking: %w", err)
	}

	return createdBooking, nil
}
