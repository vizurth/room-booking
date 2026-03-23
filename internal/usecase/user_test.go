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

// ─── Register ─────────────────────────────────────────────────────────────────

func TestRegister_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	hasher.EXPECT().
		HashPassword("password123").
		Return("hashed_password", nil)

	userRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.Email == "test@example.com" &&
				u.PasswordHash == "hashed_password" &&
				u.Role == domain.RoleUser
		})).
		Return(nil)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	user, err := uc.Register(ctx, "test@example.com", "password123", "user")

	require.NoError(t, err)
	assert.Equal(t, "test@example.com", user.Email)
	assert.Equal(t, domain.RoleUser, user.Role)
	assert.NotEmpty(t, user.Id)
}

func TestRegister_HashError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	hasher.EXPECT().
		HashPassword("password123").
		Return("", errors.New("hash error"))

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	user, err := uc.Register(ctx, "test@example.com", "password123", "user")

	require.Error(t, err)
	assert.Nil(t, user)
}

func TestRegister_UserAlreadyExists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	hasher.EXPECT().
		HashPassword("password123").
		Return("hashed_password", nil)

	userRepo.EXPECT().
		Create(ctx, mock.Anything).
		Return(domain.ErrUserAlreadyExists)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	user, err := uc.Register(ctx, "exists@example.com", "password123", "user")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrUserAlreadyExists))
	assert.Nil(t, user)
}

func TestLogin_Success(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	existingUser := &domain.User{
		Id:           "user-uuid-123",
		Email:        "test@example.com",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
	}

	userRepo.EXPECT().
		GetByEmail(ctx, "test@example.com").
		Return(existingUser, nil)

	hasher.EXPECT().
		CompareHashAndPassword("password123", "hashed_password").
		Return(nil)

	tokenGen.EXPECT().
		GenerateToken("user-uuid-123", "user").
		Return("jwt_token", nil)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.Login(ctx, "test@example.com", "password123")

	require.NoError(t, err)
	assert.Equal(t, "jwt_token", token)
}

func TestLogin_UserNotFound(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	userRepo.EXPECT().
		GetByEmail(ctx, "notfound@example.com").
		Return(nil, domain.ErrUserNotFound)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.Login(ctx, "notfound@example.com", "password123")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrUserNotFound))
	assert.Empty(t, token)
}

func TestLogin_WrongPassword(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	existingUser := &domain.User{
		Id:           "user-uuid-123",
		Email:        "test@example.com",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
	}

	userRepo.EXPECT().
		GetByEmail(ctx, "test@example.com").
		Return(existingUser, nil)

	hasher.EXPECT().
		CompareHashAndPassword("wrongpassword", "hashed_password").
		Return(errors.New("crypto/bcrypt: hashedPassword is not the hash of the given password"))

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.Login(ctx, "test@example.com", "wrongpassword")

	require.Error(t, err)
	assert.Empty(t, token)
}

func TestLogin_TokenGenerationError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	existingUser := &domain.User{
		Id:           "user-uuid-123",
		Email:        "test@example.com",
		PasswordHash: "hashed_password",
		Role:         domain.RoleUser,
	}

	userRepo.EXPECT().
		GetByEmail(ctx, "test@example.com").
		Return(existingUser, nil)

	hasher.EXPECT().
		CompareHashAndPassword("password123", "hashed_password").
		Return(nil)

	tokenGen.EXPECT().
		GenerateToken("user-uuid-123", "user").
		Return("", errors.New("token generation failed"))

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.Login(ctx, "test@example.com", "password123")

	require.Error(t, err)
	assert.Empty(t, token)
}

// ─── DummyLogin ───────────────────────────────────────────────────────────────

func TestDummyLogin_InvalidRole(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.DummyLogin(ctx, "superadmin")

	require.Error(t, err)
	assert.True(t, errors.Is(err, domain.ErrInvalidRole))
	assert.Empty(t, token)
}

func TestDummyLogin_UserExists(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	existingUser := &domain.User{
		Id:    "admin-fixed-uuid",
		Email: "admin@example.com",
		Role:  domain.RoleAdmin,
	}

	userRepo.EXPECT().
		GetByEmail(ctx, "admin@example.com").
		Return(existingUser, nil)

	tokenGen.EXPECT().
		GenerateToken("admin-fixed-uuid", "admin").
		Return("admin_jwt_token", nil)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.DummyLogin(ctx, "admin")

	require.NoError(t, err)
	assert.Equal(t, "admin_jwt_token", token)
}

func TestDummyLogin_UserNotExistsCreatesNew(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	userRepo.EXPECT().
		GetByEmail(ctx, "user@example.com").
		Return(nil, domain.ErrUserNotFound)

	userRepo.EXPECT().
		Create(ctx, mock.MatchedBy(func(u *domain.User) bool {
			return u.Email == "user@example.com" && u.Role == domain.RoleUser
		})).
		Return(nil)

	tokenGen.EXPECT().
		GenerateToken(mock.AnythingOfType("string"), "user").
		Return("user_jwt_token", nil)

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.DummyLogin(ctx, "user")

	require.NoError(t, err)
	assert.Equal(t, "user_jwt_token", token)
}

func TestDummyLogin_RepoError(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	userRepo := mocks.NewMockUserRepository(t)
	tokenGen := mocks.NewMockTokenGenerator(t)
	hasher := mocks.NewMockPasswordHasher(t)

	userRepo.EXPECT().
		GetByEmail(ctx, "user@example.com").
		Return(nil, errors.New("db connection error"))

	uc := usecase.NewUserUseCase(userRepo, tokenGen, hasher)
	token, err := uc.DummyLogin(ctx, "user")

	require.Error(t, err)
	assert.Empty(t, token)
}
