package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/google/uuid"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

const (
	emailPostfix = "@example.com"
	dummyHash    = "dummy_hash"
)

type TokenGenerator interface {
	GenerateToken(userID string, role string) (string, error)
}

type PasswordHasher interface {
	HashPassword(password string) (string, error)
	CompareHashAndPassword(password, hash string) error
}

type userUseCase struct {
	userRepo domain.UserRepository
	tokenGen TokenGenerator
	hasher   PasswordHasher
}

func NewUserUseCase(userRepo domain.UserRepository, tokenGen TokenGenerator, hasher PasswordHasher) *userUseCase {
	return &userUseCase{
		userRepo: userRepo,
		tokenGen: tokenGen,
		hasher:   hasher,
	}
}

func (uc *userUseCase) Register(ctx context.Context, email, password, role string) (*domain.User, error) {
	passwordHash, err := uc.hasher.HashPassword(password)
	if err != nil {
		return nil, fmt.Errorf("register: %w", err)
	}

	user := &domain.User{
		Id:           uuid.New().String(),
		Email:        email,
		PasswordHash: passwordHash,
		Role:         domain.Role(role),
		RegisteredAt: time.Now(),
	}

	if err = uc.userRepo.Create(ctx, user); err != nil {
		if errors.Is(err, domain.ErrUserAlreadyExists) {
			return nil, fmt.Errorf("register: %w", err)
		}

		return nil, fmt.Errorf("register: %w", err)
	}

	return user, nil
}

func (uc *userUseCase) Login(ctx context.Context, email, password string) (string, error) {
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return "", fmt.Errorf("login: %w", err)
		}

		return "", fmt.Errorf("login: %w", err)
	}

	err = uc.hasher.CompareHashAndPassword(password, user.PasswordHash)
	if err != nil {
		return "", fmt.Errorf("login: %w", err)
	}

	token, err := uc.tokenGen.GenerateToken(user.Id, string(user.Role))
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	return token, nil
}

func (uc *userUseCase) DummyLogin(ctx context.Context, role string) (string, error) {
	if role != string(domain.RoleAdmin) && role != string(domain.RoleUser) {
		return "", domain.ErrInvalidRole
	}

	email := role + emailPostfix
	user, err := uc.userRepo.GetByEmail(ctx, email)
	if err != nil {
		if !errors.Is(err, domain.ErrUserNotFound) {
			return "", fmt.Errorf("dummy login: %w", err)
		}
		user = &domain.User{
			Id:           uuid.New().String(),
			Email:        email,
			PasswordHash: dummyHash,
			Role:         domain.Role(role),
			RegisteredAt: time.Now(),
		}
		if err = uc.userRepo.Create(ctx, user); err != nil {
			return "", fmt.Errorf("dummy login: %w", err)
		}
	}

	token, err := uc.tokenGen.GenerateToken(user.Id, role)
	if err != nil {
		return "", fmt.Errorf("generate token: %w", err)
	}

	return token, nil
}
