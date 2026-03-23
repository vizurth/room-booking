//nolint:noctx
package handler_test

import (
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

// newSlotRouter создаёт тестовый роутер.
// AuthMiddleware требует валидный JWT — передаём реальный TokenManager с тестовым секретом.
func newSlotRouter(uc *mocks.MockSlotUseCase) (*gin.Engine, string) {
	manager := jwt.NewTokenManager("test-secret", time.Hour)
	token, _ := manager.GenerateToken("user-uuid", "user")

	r := gin.New()
	h := handler.NewSlotHandler(uc, manager)
	h.RegisterRoutes(r)

	return r, token
}

func doAuthRequest(r *gin.Engine, method, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, http.NoBody)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

// ─── GetAvailableSlots ────────────────────────────────────────────────────────

func TestGetAvailableSlots_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	r, token := newSlotRouter(uc)

	date, _ := time.Parse(time.DateOnly, "2026-03-25")
	now := time.Now().UTC()

	slots := []*domain.Slot{
		{
			Id:          slotId1,
			RoomId:      roomId1,
			StartTime:   now.Add(2 * time.Hour),
			EndTime:     now.Add(150 * time.Minute),
			IsAvailable: true,
		},
	}

	uc.EXPECT().
		GetAvailableSlots(mock.Anything, roomId1, date).
		Return(slots, nil)

	w := doAuthRequest(r, http.MethodGet, "/rooms/room-1/slots/list?date=2026-03-25", token)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	slotsResp := resp["slots"].([]any)
	assert.Len(t, slotsResp, 1)
}

func TestGetAvailableSlots_EmptyList(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	r, token := newSlotRouter(uc)

	date, _ := time.Parse(time.DateOnly, "2026-03-25")

	uc.EXPECT().
		GetAvailableSlots(mock.Anything, roomId1, date).
		Return([]*domain.Slot{}, nil)

	w := doAuthRequest(r, http.MethodGet, "/rooms/room-1/slots/list?date=2026-03-25", token)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	slotsResp := resp["slots"].([]any)
	assert.Len(t, slotsResp, 0)
}

func TestGetAvailableSlots_MissingDate(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	r, token := newSlotRouter(uc)

	w := doAuthRequest(r, http.MethodGet, "/rooms/room-1/slots/list", token)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetAvailableSlots_InvalidDateFormat(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	r, token := newSlotRouter(uc)

	w := doAuthRequest(r, http.MethodGet, "/rooms/room-1/slots/list?date=25-03-2026", token)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestGetAvailableSlots_Unauthorized(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	manager := jwt.NewTokenManager("test-secret", time.Hour)

	r := gin.New()
	h := handler.NewSlotHandler(uc, manager)
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodGet, "/rooms/room-1/slots/list?date=2026-03-25", http.NoBody)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestGetAvailableSlots_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	r, token := newSlotRouter(uc)

	date, _ := time.Parse(time.DateOnly, "2026-03-25")

	uc.EXPECT().
		GetAvailableSlots(mock.Anything, roomId1, date).
		Return(nil, errors.New("db error"))

	w := doAuthRequest(r, http.MethodGet, "/rooms/room-1/slots/list?date=2026-03-25", token)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestGetAvailableSlots_SlotNotFound(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockSlotUseCase(t)
	r, token := newSlotRouter(uc)

	date, _ := time.Parse(time.DateOnly, "2026-03-25")

	uc.EXPECT().
		GetAvailableSlots(mock.Anything, roomId1, date).
		Return(nil, domain.ErrSlotNotFound)

	w := doAuthRequest(r, http.MethodGet, "/rooms/room-1/slots/list?date=2026-03-25", token)

	assert.Equal(t, http.StatusNotFound, w.Code)
}
