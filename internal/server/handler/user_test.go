//nolint:noctx
package handler_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
	"github.com/vizurth/test-backend-1-vizurth/internal/server/handler"
	"github.com/vizurth/test-backend-1-vizurth/mocks"
)

func init() {
	gin.SetMode(gin.TestMode)
}

func newUserRouter(uc *mocks.MockUserUseCase) *gin.Engine {
	r := gin.New()
	h := handler.NewUserHandler(uc)
	h.RegisterRoutes(r)

	return r
}

func doRequest(r *gin.Engine, method, path string, body any) *httptest.ResponseRecorder {
	var buf bytes.Buffer
	if body != nil {
		_ = json.NewEncoder(&buf).Encode(body)
	}
	req := httptest.NewRequest(method, path, &buf)
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	return w
}

func TestRegister_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Register(mock.Anything, "test@example.com", "password123", "user").
		Return(&domain.User{
			Id:    "user-uuid",
			Email: "test@example.com",
			Role:  domain.RoleUser,
		}, nil)

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/register", map[string]string{
		"email":    "test@example.com",
		"password": "password123",
		"role":     "user",
	})

	assert.Equal(t, http.StatusCreated, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	user := resp["user"].(map[string]any)
	assert.Equal(t, "test@example.com", user["email"])
}

func TestRegister_InvalidJSON(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)
	r := newUserRouter(uc)

	req := httptest.NewRequest(http.MethodPost, "/register", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_EmptyEmail(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)
	r := newUserRouter(uc)

	w := doRequest(r, http.MethodPost, "/register", map[string]string{
		"email":    "",
		"password": "password123",
		"role":     "user",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_InvalidRole(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Register(mock.Anything, "test@example.com", "password123", "superadmin").
		Return(nil, domain.ErrInvalidRole)

	r := newUserRouter(uc)

	w := doRequest(r, http.MethodPost, "/register", map[string]string{
		"email":    "test@example.com",
		"password": "password123",
		"role":     "superadmin",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_UserAlreadyExists(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Register(mock.Anything, "exists@example.com", "password123", "user").
		Return(nil, domain.ErrUserAlreadyExists)

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/register", map[string]string{
		"email":    "exists@example.com",
		"password": "password123",
		"role":     "user",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestRegister_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Register(mock.Anything, "test@example.com", "password123", "user").
		Return(nil, errors.New("db error"))

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/register", map[string]string{
		"email":    "test@example.com",
		"password": "password123",
		"role":     "user",
	})

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestLogin_Success(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Login(mock.Anything, "test@example.com", "password123").
		Return("jwt_token", nil)

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/login", map[string]string{
		"email":    "test@example.com",
		"password": "password123",
	})

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "jwt_token", resp["token"])
}

func TestLogin_EmptyCredentials(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)
	r := newUserRouter(uc)

	w := doRequest(r, http.MethodPost, "/login", map[string]string{
		"email":    "",
		"password": "",
	})

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogin_UserNotFound(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Login(mock.Anything, "notfound@example.com", "password123").
		Return("", domain.ErrUserNotFound)

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/login", map[string]string{
		"email":    "notfound@example.com",
		"password": "password123",
	})

	assert.Equal(t, http.StatusUnauthorized, w.Code)
}

func TestLogin_WrongPassword(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		Login(mock.Anything, "test@example.com", "wrongpassword").
		Return("", errors.New("invalid password"))

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/login", map[string]string{
		"email":    "test@example.com",
		"password": "wrongpassword",
	})

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}

func TestLogin_InvalidJSON(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)
	r := newUserRouter(uc)

	req := httptest.NewRequest(http.MethodPost, "/login", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDummyLogin_Success_User(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		DummyLogin(mock.Anything, "user").
		Return("user_jwt_token", nil)

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/dummyLogin", map[string]string{
		"role": "user",
	})

	assert.Equal(t, http.StatusOK, w.Code)

	var resp map[string]any
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &resp))
	assert.Equal(t, "user_jwt_token", resp["token"])
}

func TestDummyLogin_Success_Admin(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		DummyLogin(mock.Anything, "admin").
		Return("admin_jwt_token", nil)

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/dummyLogin", map[string]string{
		"role": "admin",
	})

	assert.Equal(t, http.StatusOK, w.Code)
}

func TestDummyLogin_InvalidRole(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		DummyLogin(mock.Anything, "superadmin").
		Return("", domain.ErrInvalidRole)

	r := newUserRouter(uc)

	w := doRequest(r, http.MethodPost, "/dummyLogin", map[string]string{
		"role": "superadmin",
	})

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDummyLogin_InvalidJSON(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)
	r := newUserRouter(uc)

	req := httptest.NewRequest(http.MethodPost, "/dummyLogin", bytes.NewBufferString("not-json"))
	req.Header.Set("Content-Type", "application/json")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code)
}

func TestDummyLogin_InternalError(t *testing.T) {
	t.Parallel()
	uc := mocks.NewMockUserUseCase(t)

	uc.EXPECT().
		DummyLogin(mock.Anything, "user").
		Return("", errors.New("token generation failed"))

	r := newUserRouter(uc)
	w := doRequest(r, http.MethodPost, "/dummyLogin", map[string]string{
		"role": "user",
	})

	assert.Equal(t, http.StatusInternalServerError, w.Code)
}
