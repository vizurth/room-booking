package jwt_test

import (
	"testing"
	"time"

	gojwt "github.com/golang-jwt/jwt/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vizurth/test-backend-1-vizurth/internal/jwt"
)

func newManager() *jwt.TokenManager {
	return jwt.NewTokenManager("test-secret", 24*time.Hour)
}

func TestGenerateToken_Success(t *testing.T) {
	t.Parallel()
	m := newManager()

	token, err := m.GenerateToken("user-uuid-123", "admin")

	require.NoError(t, err)
	assert.NotEmpty(t, token)
}

func TestParseToken_Success(t *testing.T) {
	t.Parallel()
	m := newManager()

	token, err := m.GenerateToken("user-uuid-123", "admin")
	require.NoError(t, err)

	claims, err := m.ParseToken(token)

	require.NoError(t, err)
	assert.Equal(t, "user-uuid-123", claims.UserID)
	assert.Equal(t, "admin", claims.Role)
}

func TestParseToken_InvalidToken(t *testing.T) {
	t.Parallel()
	m := newManager()

	_, err := m.ParseToken("invalid.token.string")

	require.Error(t, err)
}

func TestParseToken_EmptyToken(t *testing.T) {
	t.Parallel()
	m := newManager()

	_, err := m.ParseToken("")

	require.Error(t, err)
}

func TestParseToken_WrongSecret(t *testing.T) {
	t.Parallel()
	m1 := jwt.NewTokenManager("secret-1", 24*time.Hour)
	m2 := jwt.NewTokenManager("secret-2", 24*time.Hour)

	token, err := m1.GenerateToken("user-uuid", "user")
	require.NoError(t, err)

	_, err = m2.ParseToken(token)

	require.Error(t, err)
}

func TestGenerateToken_UserRole(t *testing.T) {
	t.Parallel()
	m := newManager()

	token, err := m.GenerateToken("user-uuid", "user")
	require.NoError(t, err)

	claims, err := m.ParseToken(token)

	require.NoError(t, err)
	assert.Equal(t, "user", claims.Role)
	assert.Equal(t, "user-uuid", claims.UserID)
}

func TestParseToken_ExpiredToken(t *testing.T) {
	t.Parallel()
	m := jwt.NewTokenManager("test-secret", -1*time.Hour)

	token, err := m.GenerateToken("user-uuid", "user")
	require.NoError(t, err)

	_, err = m.ParseToken(token)

	require.Error(t, err)
}

// TestParseToken_WrongSigningMethod покрывает ветку проверки алгоритма подписи.
// Создаём токен вручную с SigningMethodNone — ParseToken должен вернуть ошибку
// на проверке `token.Method.(*jwt.SigningMethodHMAC)`.
func TestParseToken_WrongSigningMethod(t *testing.T) {
	t.Parallel()
	claims := gojwt.RegisteredClaims{}
	token := gojwt.NewWithClaims(gojwt.SigningMethodNone, claims)
	tokenStr, err := token.SignedString(gojwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	m := newManager()
	_, err = m.ParseToken(tokenStr)

	require.Error(t, err)
}
