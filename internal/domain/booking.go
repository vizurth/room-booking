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
	BookingStatusCanceled BookingStatus = "canceled"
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

func (n *Booking) IsOwnedBy(userId string) bool {
	return n.UserId == userId
}

type BookingRepository interface {
	Create(ctx context.Context, booking *Booking) error
	GetByID(ctx context.Context, id string) (*Booking, error)
	Update(ctx context.Context, booking *Booking) error
	GetFutureByUserID(ctx context.Context, userID string, now time.Time) ([]*Booking, error)
	GetAll(ctx context.Context, limit, offset int) ([]*Booking, error)
}

type BookingUseCase interface {
	CreateBooking(ctx context.Context, userId, slotId string, createConferenceLink bool) (*Booking, error)
	CancelBooking(ctx context.Context, userId, bookingId string) error
	GetMyBookings(ctx context.Context, userId string) ([]*Booking, error)
	GetAllBookings(ctx context.Context, limit, offset int) ([]*Booking, error)
}
