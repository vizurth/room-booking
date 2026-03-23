package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrBookingNotFound   = errors.New("booking not found")
	ErrForbidden         = errors.New("forbidden: you can only manage your own bookings")
	ErrSlotAlreadyBooked = errors.New("slot is already booked")
	ErrBookingIdRequired = errors.New("booking ID is required")
)

type BookingStatus string

const (
	BookingStatusActive   BookingStatus = "active"
	BookingStatusCanceled BookingStatus = "cancelled"
)

type Booking struct {
	Id             string
	SlotId         string
	UserId         string
	Status         BookingStatus
	ConferenceLink string
	CreatedAt      time.Time
}

func (b *Booking) Cancel() bool {
	if b.Status == BookingStatusCanceled {
		return false
	}
	b.Status = BookingStatusCanceled

	return true
}

func (b *Booking) IsOwnedBy(userId string) bool {
	return b.UserId == userId
}

type BookingRepository interface {
	Create(ctx context.Context, booking *Booking) error
	GetByID(ctx context.Context, id string) (*Booking, error)
	Update(ctx context.Context, booking *Booking) error
	GetFutureByUserID(ctx context.Context, userID string, now time.Time) ([]*Booking, error)
	GetAll(ctx context.Context, limit, offset int) ([]*Booking, error)
	GetTotalCount(ctx context.Context) (int, error)
}

type BookingUseCase interface {
	CreateBookingWithConference(ctx context.Context, userId, slotId string) (*Booking, error)
	CreateBooking(ctx context.Context, userId, slotId string) (*Booking, error)
	CancelBooking(ctx context.Context, userId, bookingId string) error
	GetMyBookings(ctx context.Context, userId string) ([]*Booking, error)
	GetAllBookings(ctx context.Context, limit, offset int) ([]*Booking, error)
	GetTotalCount(ctx context.Context) (int, error)
}
