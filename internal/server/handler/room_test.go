//nolint:noctx
package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/jwt"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/handler"
	"github.com/vizurth/test-backend-1-vizurth/mocks"
)

func newRoomRouter(uc *mocks.MockRoomUseCase, role string) (*gin.Engine, string) {
	manager := jwt.NewTokenManager("test-secret", time.Hour)
	token, _ := manager.GenerateToken("user-uuid", role)

	r := gin.New()
	h := handler.NewRoomHandler(uc, manager)
	h.RegisterRoutes(r)

	return r, token
}

func TestListRooms_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "user")

	uc.EXPECT().
		GetAllRooms(mock.Anything).
		Return([]*domain.Room{
			{Id: roomId1, Name: "Loft", Capacity: 4},
			{Id: "room-2", Name: "Panorama", Capacity: 10},
		}, nil)

	w := doAuthRequest(r, http.MethodGet, "/rooms/list", token)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	rooms := resp["rooms"].([]any)
	assert.Len(t, rooms, 2)
}

func TestListRooms_EmptyList(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "user")

	uc.EXPECT().
		GetAllRooms(mock.Anything).
		Return([]*domain.Room{}, nil)

	w := doAuthRequest(r, http.MethodGet, "/rooms/list", token)

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestListRooms_Unauthorized(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	manager := jwt.NewTokenManager("test-secret", time.Hour)

	r := gin.New()
	h := handler.NewRoomHandler(uc, manager)
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/rooms/list", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestListRooms_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "user")

	uc.EXPECT().
		GetAllRooms(mock.Anything).
		Return(nil, errors.New("db error"))

	w := doAuthRequest(r, http.MethodGet, "/rooms/list", token)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCreateRoom_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "Loft", "Маленькая комната", 4).
		Return(&domain.Room{
			Id:       roomId1,
			Name:     "Loft",
			Capacity: 4,
		}, nil)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":        "Loft",
		"description": "Маленькая комната",
		"capacity":    4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	room := resp["room"].(map[string]any)
	assert.Equal(t, "Loft", room["name"])
}

func TestCreateRoom_ForbiddenForUser(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "user") // user не может создавать комнаты

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "Loft",
		"capacity": 4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestCreateRoom_InvalidJSON(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	req := httptest.NewRequest(http.MethodPost, "/rooms/create", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateRoom_EmptyName(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "", "", 4).
		Return(nil, domain.ErrInvalidRoomName)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "",
		"capacity": 4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateRoom_InvalidCapacity(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "Loft", "", 0).
		Return(nil, domain.ErrInvalidCapacity)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "Loft",
		"capacity": 0,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateRoom_ErrInvalidRoomName(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "Loft", "", 4).
		Return(nil, domain.ErrInvalidRoomName)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "Loft",
		"capacity": 4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateRoom_ErrInvalidCapacity(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "Loft", "", 4).
		Return(nil, domain.ErrInvalidCapacity)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "Loft",
		"capacity": 4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateRoom_ErrRoomAlreadyExists(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "Loft", "", 4).
		Return(nil, domain.ErrRoomAlreadyExists)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "Loft",
		"capacity": 4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateRoom_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockRoomUseCase(t)
	r, token := newRoomRouter(uc, "admin")

	uc.EXPECT().
		CreateRoom(mock.Anything, "Loft", "", 4).
		Return(nil, errors.New("db error"))

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"name":     "Loft",
		"capacity": 4,
	})
	req := httptest.NewRequest(http.MethodPost, "/rooms/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
