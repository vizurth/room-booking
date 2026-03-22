package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrRoomNotFound            = errors.New("room not found")
	ErrRoomAlreadyExists       = errors.New("room with this name already exists")
	ErrInvalidRoomName         = errors.New("invalid room name")
	ErrInvalidCapacity         = errors.New("invalid room capacity")
	ErrRoomIdRequired          = errors.New("room ID is required")
	ErrRoomIdAndSlotIdRequired = errors.New("room ID and slot ID are required")
	ErrSlotNotInRoom           = errors.New("slot does not belong to the specified room")
)

type Room struct {
	Id          string
	Name        string
	Description string
	Capacity    int
	CreatedAt   time.Time
}

func (r *Room) Validate() error {
	if r.Capacity <= 0 {
		return ErrInvalidCapacity
	}
	if r.Name == "" {
		return ErrInvalidRoomName
	}

	return nil
}

type RoomRepository interface {
	Create(ctx context.Context, room *Room) error
	GetAll(ctx context.Context) ([]*Room, error)
}

type RoomUseCase interface {
	CreateRoom(ctx context.Context, name, description string, capacity int) (*Room, error)
	GetAllRooms(ctx context.Context) ([]*Room, error)
}
