package domain

import (
	"context"
	"errors"
)

var (
	ErrRoomNotFound      = errors.New("room not found")
	ErrRoomAlreadyExists = errors.New("room with this name already exists")
	ErrInvalidRoomName   = errors.New("invalid room name")
	ErrInvalidCapacity   = errors.New("invalid room capacity")
)

type Room struct {
	Id          string
	Name        string
	Description string
	Capacity    int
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
	Create(ctx context.Context, name, description string, capacity int) (*Room, error)
	GetAll(ctx context.Context) ([]*Room, error)
}

type RoomUseCase interface {
	CreateRoom(ctx context.Context, name, description string, capacity int) (*Room, error)
	GetAllRooms(ctx context.Context) ([]*Room, error)
}
