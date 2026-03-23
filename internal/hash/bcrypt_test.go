package hash_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/vizurth/test-backend-1-vizurth/internal/hash"
)

func TestHashPassword_Success(t *testing.T) {
	t.Parallel()
	h := hash.NewBcryptHasher()

	hashed, err := h.HashPassword("mypassword")

	require.NoError(t, err)
	assert.NotEmpty(t, hashed)
	assert.NotEqual(t, "mypassword", hashed)
}

func TestHashPassword_DifferentHashes(t *testing.T) {
	t.Parallel()
	h := hash.NewBcryptHasher()

	hash1, err := h.HashPassword("mypassword")
	require.NoError(t, err)

	hash2, err := h.HashPassword("mypassword")
	require.NoError(t, err)

	// bcrypt генерирует разные хеши для одного пароля (разная соль)
	assert.NotEqual(t, hash1, hash2)
}

func TestCompareHashAndPassword_Success(t *testing.T) {
	t.Parallel()
	h := hash.NewBcryptHasher()

	hashed, err := h.HashPassword("mypassword")
	require.NoError(t, err)

	err = h.CompareHashAndPassword("mypassword", hashed)

	require.NoError(t, err)
}

func TestCompareHashAndPassword_WrongPassword(t *testing.T) {
	t.Parallel()
	h := hash.NewBcryptHasher()

	hashed, err := h.HashPassword("mypassword")
	require.NoError(t, err)

	err = h.CompareHashAndPassword("wrongpassword", hashed)

	require.Error(t, err)
}

func TestCompareHashAndPassword_EmptyPassword(t *testing.T) {
	t.Parallel()
	h := hash.NewBcryptHasher()

	hashed, err := h.HashPassword("mypassword")
	require.NoError(t, err)

	err = h.CompareHashAndPassword("", hashed)

	require.Error(t, err)
}

func TestHash_And_Compare_Consistency(t *testing.T) {
	t.Parallel()
	h := hash.NewBcryptHasher()

	// Hash и HashPassword — одно и то же
	hashed, err := h.Hash("testpass")
	require.NoError(t, err)

	// Compare и CompareHashAndPassword — одно и то же
	err = h.Compare(hashed, "testpass")
	require.NoError(t, err)

	err = h.Compare(hashed, "wrongpass")
	require.Error(t, err)
}
