package usecase_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/usecase"
	"github.com/vizurth/test-backend-1-vizurth/mocks"
)

func TestCreateRoom_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	roomRepo := mocks.NewMockRoomRepository(t)

	roomRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(r *domain.Room) bool {
			return r.Name == "Loft" &&
				r.Description == "Маленькая комната" &&
				r.Capacity == 4 &&
				r.Id != ""
		})).
		Return(nil)

	uc := usecase.NewRoomUseCase(roomRepo)
	room, err := uc.CreateRoom(ctx, "Loft", "Маленькая комната", 4)

	require.NoError(t, err)
	assert.NotNil(t, room)
	assert.Equal(t, "Loft", room.Name)
	assert.Equal(t, 4, room.Capacity)
	assert.NotEmpty(t, room.Id)
}

func TestCreateRoom_InvalidName(t *testing.T) {
	t.Parallel()
	roomRepo := mocks.NewMockRoomRepository(t)

	uc := usecase.NewRoomUseCase(roomRepo)
	room, err := uc.CreateRoom(context.Background(), "", "desc", 4)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidRoomName))
	assert.Nil(t, room)
}

func TestCreateRoom_InvalidCapacity(t *testing.T) {
	t.Parallel()
	roomRepo := mocks.NewMockRoomRepository(t)

	uc := usecase.NewRoomUseCase(roomRepo)
	room, err := uc.CreateRoom(context.Background(), "Loft", "desc", 0)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidCapacity))
	assert.Nil(t, room)
}

func TestCreateRoom_NegativeCapacity(t *testing.T) {
	t.Parallel()
	roomRepo := mocks.NewMockRoomRepository(t)

	uc := usecase.NewRoomUseCase(roomRepo)
	room, err := uc.CreateRoom(context.Background(), "Loft", "desc", -1)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidCapacity))
	assert.Nil(t, room)
}

func TestCreateRoom_AlreadyExists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	roomRepo := mocks.NewMockRoomRepository(t)

	roomRepo.EXPECT().
		Create(ctx, mock.Anything).
		Return(domain.ErrRoomAlreadyExists)

	uc := usecase.NewRoomUseCase(roomRepo)
	room, err := uc.CreateRoom(ctx, "Loft", "desc", 4)

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrRoomAlreadyExists))
	assert.Nil(t, room)
}

func TestCreateRoom_RepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	roomRepo := mocks.NewMockRoomRepository(t)

	roomRepo.EXPECT().
		Create(ctx, mock.Anything).
		Return(errors.New("db error"))

	uc := usecase.NewRoomUseCase(roomRepo)
	room, err := uc.CreateRoom(ctx, "Loft", "desc", 4)

	require.Error(t, err)
	assert.Nil(t, room)
}

// ─── GetAllRooms ──────────────────────────────────────────────────────────────

func TestGetAllRooms_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	roomRepo := mocks.NewMockRoomRepository(t)

	expected := []*domain.Room{
		{Id: roomId1, Name: "Loft", Capacity: 4},
		{Id: "room-2", Name: "Panorama", Capacity: 10},
	}

	roomRepo.EXPECT().
		GetAll(ctx).
		Return(expected, nil)

	uc := usecase.NewRoomUseCase(roomRepo)
	rooms, err := uc.GetAllRooms(ctx)

	require.NoError(t, err)
	assert.Len(t, rooms, 2)
	assert.Equal(t, "Loft", rooms[0].Name)
}

func TestGetAllRooms_ReturnsEmptySlice(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	roomRepo := mocks.NewMockRoomRepository(t)

	roomRepo.EXPECT().
		GetAll(ctx).
		Return(nil, nil)

	uc := usecase.NewRoomUseCase(roomRepo)
	rooms, err := uc.GetAllRooms(ctx)

	require.NoError(t, err)
	assert.NotNil(t, rooms)
	assert.Len(t, rooms, 0)
}

func TestGetAllRooms_RepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	roomRepo := mocks.NewMockRoomRepository(t)

	roomRepo.EXPECT().
		GetAll(ctx).
		Return(nil, errors.New("db error"))

	uc := usecase.NewRoomUseCase(roomRepo)
	rooms, err := uc.GetAllRooms(ctx)

	require.Error(t, err)
	assert.Nil(t, rooms)
}
