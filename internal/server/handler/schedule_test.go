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

func newScheduleRouter(scheduleUc *mocks.MockScheduleUseCase, slotUc *mocks.MockSlotUseCase, role string) (*gin.Engine, string) {
	manager := jwt.NewTokenManager("test-secret", time.Hour)
	token, _ := manager.GenerateToken("user-uuid", role)

	r := gin.New()
	h := handler.NewScheduleHandler(scheduleUc, slotUc, manager)
	h.RegisterRoutes(r)

	return r, token
}

func scheduleBody(days []int, start, end string) *bytes.Buffer {
	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{
		"daysOfWeek": days,
		"startTime":  start,
		"endTime":    end,
	})

	return &buf
}

func doAdminRequest(r *gin.Engine, method, path, token string, body *bytes.Buffer) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, body)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

// ─── CreateSchedule ───────────────────────────────────────────────────────────

func TestCreateSchedule_Success(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	scheduleUc.EXPECT().
		CreateSchedule(mock.Anything, roomId1,
			[]time.Weekday{time.Monday, time.Wednesday}, // days 2,4 → Weekday(1), Weekday(3)
			"09:00", "18:00",
		).
		Return(&domain.Schedule{
			Id:         "sched-1",
			RoomId:     roomId1,
			DaysOfWeek: []time.Weekday{time.Monday, time.Wednesday},
			StartTime:  time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
			EndTime:    time.Date(0, time.January, 1, 18, 0, 0, 0, time.UTC),
		}, nil)

	slotUc.EXPECT().
		GenerateSlotsForRoom(mock.Anything, roomId1, 14).
		Return(nil)

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{2, 4}, "09:00", "18:00"))

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	schedule := resp["schedule"].(map[string]any)
	assert.Equal(t, roomId1, schedule["roomId"])
}

func TestCreateSchedule_ForbiddenForUser(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "user")

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{1}, "09:00", "18:00"))

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestCreateSchedule_Unauthorized(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	manager := jwt.NewTokenManager("test-secret", time.Hour)

	r := gin.New()
	h := handler.NewScheduleHandler(scheduleUc, slotUc, manager)
	h.RegisterRoutes(r)

	req := httptest.NewRequest(http.MethodPost, "/rooms/room-1/schedule/create",
		scheduleBody([]int{1}, "09:00", "18:00"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestCreateSchedule_InvalidJSON(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	req := httptest.NewRequest(http.MethodPost, "/rooms/room-1/schedule/create",
		bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateSchedule_EmptyDaysOfWeek(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{}, "09:00", "18:00"))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateSchedule_InvalidDayOfWeek(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	// день 8 — невалидный (допустимо 1-7)
	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{8}, "09:00", "18:00"))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateSchedule_RoomNotFound(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	scheduleUc.EXPECT().
		CreateSchedule(mock.Anything, roomId1, mock.Anything, "09:00", "18:00").
		Return(nil, domain.ErrRoomNotFound)

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{1}, "09:00", "18:00"))

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateSchedule_AlreadyExists(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	scheduleUc.EXPECT().
		CreateSchedule(mock.Anything, roomId1, mock.Anything, "09:00", "18:00").
		Return(nil, domain.ErrScheduleAlreadyExists)

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{1}, "09:00", "18:00"))

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	errResp := resp["error"].(map[string]any)
	assert.Equal(t, "SCHEDULE_EXISTS", errResp["code"])
}

func TestCreateSchedule_InternalError(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	scheduleUc.EXPECT().
		CreateSchedule(mock.Anything, roomId1, mock.Anything, "09:00", "18:00").
		Return(nil, errors.New("db error"))

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{1}, "09:00", "18:00"))

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestCreateSchedule_SlotGenerationError_StillReturns201(t *testing.T) {
	t.Parallel()
	scheduleUc := mocks.NewMockScheduleUseCase(t)
	slotUc := mocks.NewMockSlotUseCase(t)
	r, token := newScheduleRouter(scheduleUc, slotUc, "admin")

	scheduleUc.EXPECT().
		CreateSchedule(mock.Anything, roomId1, mock.Anything, "09:00", "18:00").
		Return(&domain.Schedule{
			Id:         "sched-1",
			RoomId:     roomId1,
			DaysOfWeek: []time.Weekday{time.Monday},
			StartTime:  time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
			EndTime:    time.Date(0, time.January, 1, 18, 0, 0, 0, time.UTC),
		}, nil)

	// Генерация слотов упала — но расписание всё равно создано, возвращаем 201
	slotUc.EXPECT().
		GenerateSlotsForRoom(mock.Anything, roomId1, 14).
		Return(errors.New("slot generation failed"))

	w := doAdminRequest(r, http.MethodPost, "/rooms/room-1/schedule/create", token,
		scheduleBody([]int{1}, "09:00", "18:00"))

	assert.Equal(t, http.StatusCreated, w.Code)
}
