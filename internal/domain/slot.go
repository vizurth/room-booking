package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrSlotNotFound   = errors.New("slot not found")
	ErrSlotOccupied   = errors.New("slot is already occupied")
	ErrSlotInPast     = errors.New("cannot book a slot in the past")
	ErrSlotIdRequired = errors.New("slot ID is required")
)

type Slot struct {
	Id          string
	RoomId      string
	StartTime   time.Time
	EndTime     time.Time
	IsAvailable bool
}

func (s *Slot) IsPast(now time.Time) bool {
	return s.StartTime.Before(now)
}

func (s *Slot) Book() error {
	if !s.IsAvailable {
		return ErrSlotOccupied
	}
	s.IsAvailable = false

	return nil
}

func (s *Slot) Cancel() {
	s.IsAvailable = true
}

func (s *Slot) Disable() {
	s.IsAvailable = false
}

type SlotRepository interface {
	CreateBulk(ctx context.Context, slots []*Slot) error
	GetAvailableByRoomAndTime(ctx context.Context, roomId string, date time.Time) ([]*Slot, error)
	GetById(ctx context.Context, slotId string) (*Slot, error)
	Update(ctx context.Context, slot *Slot) error
}

type SlotUseCase interface {
	GetAvailableSlots(ctx context.Context, roomId string, date time.Time) ([]*Slot, error)
	CancelSlot(ctx context.Context, roomId string, slotId string) error
}

type SlotGenerator interface {
	GenerateSlots(ctx context.Context, daysAhead int) error
	GenerateSlotsForRoom(ctx context.Context, roomId string, daysAhead int) error
}

type SlotService interface {
	SlotUseCase
	SlotGenerator
}
