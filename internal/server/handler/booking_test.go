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

const (
	slotId1 = "slot-1"
	roomId1 = "room-1"
)

func newBookingRouter(uc *mocks.MockBookingUseCase, role string) (*gin.Engine, string) {
	manager := jwt.NewTokenManager("test-secret", time.Hour)
	token, _ := manager.GenerateToken("user-uuid", role)

	r := gin.New()
	h := handler.NewBookingHandler(uc, manager)
	h.RegisterRoutes(r)

	return r, token
}

// ─── CreateBooking ────────────────────────────────────────────────────────────

func TestCreateBooking_HandlerSuccess(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CreateBookingWithConference(mock.Anything, "user-uuid", slotId1).
		Return(&domain.Booking{
			Id:        "booking-1",
			SlotId:    slotId1,
			UserId:    "user-uuid",
			Status:    domain.BookingStatusActive,
			CreatedAt: time.Now().UTC(),
		}, nil)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{"slotId": slotId1})
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	booking := resp["booking"].(map[string]any)
	assert.Equal(t, slotId1, booking["slotId"])
}

func TestCreateBooking_ForbiddenForAdmin(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "admin")

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{"slotId": slotId1})
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestCreateBooking_InvalidJSON(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	req := httptest.NewRequest(http.MethodPost, "/bookings/create", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateBooking_EmptySlotId(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{"slotId": ""})
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestCreateBooking_SlotAlreadyBooked(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CreateBookingWithConference(mock.Anything, "user-uuid", slotId1).
		Return(nil, domain.ErrSlotAlreadyBooked)

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{"slotId": slotId1})
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	errResp := resp["error"].(map[string]any)
	assert.Equal(t, "SLOT_ALREADY_BOOKED", errResp["code"])
}

func TestCreateBooking_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CreateBookingWithConference(mock.Anything, "user-uuid", slotId1).
		Return(nil, errors.New("db error"))

	var buf bytes.Buffer
	_ = json.NewEncoder(&buf).Encode(map[string]any{"slotId": slotId1})
	req := httptest.NewRequest(http.MethodPost, "/bookings/create", &buf)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── ListUserBookings ─────────────────────────────────────────────────────────

func TestListUserBookings_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "admin")

	uc.EXPECT().
		GetAllBookings(mock.Anything, 20, 0).
		Return([]*domain.Booking{
			{Id: "b-1", SlotId: slotId1, UserId: "user-uuid", Status: domain.BookingStatusActive},
		}, nil)

	uc.EXPECT().
		GetTotalCount(mock.Anything).
		Return(1, nil)

	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	bookings := resp["bookings"].([]any)
	assert.Len(t, bookings, 1)
}

func TestListUserBookings_ForbiddenForUser(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestListUserBookings_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "admin")

	uc.EXPECT().
		GetAllBookings(mock.Anything, 20, 0).
		Return(nil, errors.New("db error"))

	req := httptest.NewRequest(http.MethodGet, "/bookings/list", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestListUserBookings_Pagination(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "admin")

	// page=2, pageSize=10 → offset=10
	uc.EXPECT().
		GetAllBookings(mock.Anything, 10, 10).
		Return([]*domain.Booking{}, nil)

	uc.EXPECT().
		GetTotalCount(mock.Anything).
		Return(15, nil)

	req := httptest.NewRequest(http.MethodGet, "/bookings/list?page=2&pageSize=10", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	pagination := resp["pagination"].(map[string]any)
	assert.Equal(t, float64(15), pagination["total"])
}

// ─── ListMyBookings ───────────────────────────────────────────────────────────

func TestListMyBookings_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		GetMyBookings(mock.Anything, "user-uuid").
		Return([]*domain.Booking{
			{Id: "b-1", SlotId: slotId1, UserId: "user-uuid", Status: domain.BookingStatusActive},
		}, nil)

	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	bookings := resp["bookings"].([]any)
	assert.Len(t, bookings, 1)
}

func TestListMyBookings_ForbiddenForAdmin(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "admin")

	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestListMyBookings_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		GetMyBookings(mock.Anything, "user-uuid").
		Return(nil, errors.New("db error"))

	req := httptest.NewRequest(http.MethodGet, "/bookings/my", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

// ─── CancelBooking ────────────────────────────────────────────────────────────

func TestCancelBooking_HandlerSuccess(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CancelBooking(mock.Anything, "user-uuid", "booking-1").
		Return(nil)

	req := httptest.NewRequest(http.MethodPost, "/bookings/booking-1/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "booking cancelled successfully", resp["message"])
}

func TestCancelBooking_NotFound(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CancelBooking(mock.Anything, "user-uuid", "booking-1").
		Return(domain.ErrBookingNotFound)

	req := httptest.NewRequest(http.MethodPost, "/bookings/booking-1/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusNotFound, w.Code)
}

func TestCancelBooking_Forbidden(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CancelBooking(mock.Anything, "user-uuid", "booking-1").
		Return(domain.ErrForbidden)

	req := httptest.NewRequest(http.MethodPost, "/bookings/booking-1/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	errResp := resp["error"].(map[string]any)
	assert.Equal(t, "FORBIDDEN", errResp["code"])
}

func TestCancelBooking_ForbiddenForAdmin(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "admin")

	req := httptest.NewRequest(http.MethodPost, "/bookings/booking-1/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusForbidden, w.Code)
}

func TestCancelBooking_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockBookingUseCase(t)
	r, token := newBookingRouter(uc, "user")

	uc.EXPECT().
		CancelBooking(mock.Anything, "user-uuid", "booking-1").
		Return(errors.New("db error"))

	req := httptest.NewRequest(http.MethodPost, "/bookings/booking-1/cancel", nil)
	req.Header.Set("Authorization", "Bearer "+token)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
