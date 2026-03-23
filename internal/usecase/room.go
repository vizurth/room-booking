package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type roomUseCase struct {
	roomRepo domain.RoomRepository
}

func NewRoomUseCase(roomRepo domain.RoomRepository) domain.RoomUseCase {
	return &roomUseCase{
		roomRepo: roomRepo,
	}
}

func (uc *roomUseCase) CreateRoom(ctx context.Context, name, description string, capacity int) (*domain.Room, error) {
	room := &domain.Room{
		Id:          uuid.New().String(),
		Name:        name,
		Description: description,
		Capacity:    capacity,
		CreatedAt:   time.Now().UTC(),
	}

	if err := room.Validate(); err != nil {
		return nil, fmt.Errorf("validate room: %w", err)
	}

	if err := uc.roomRepo.Create(ctx, room); err != nil {
		if errors.Is(err, domain.ErrRoomAlreadyExists) {
			return nil, fmt.Errorf("create room: %w", err)
		}

		return nil, fmt.Errorf("create room: %w", err)
	}

	return room, nil
}

func (uc *roomUseCase) GetAllRooms(ctx context.Context) ([]*domain.Room, error) {
	rooms, err := uc.roomRepo.GetAll(ctx)
	if err != nil {
		return nil, err
	}

	if rooms == nil {
		rooms = []*domain.Room{}
	}

	return rooms, nil
}
