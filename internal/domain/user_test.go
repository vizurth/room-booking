package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

func TestUser_IsAdmin(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		user     domain.User
		expected bool
	}{
		{
			name: "Admin user",
			user: domain.User{
				Id:           "1",
				Email:        "test_admin@email.com",
				PasswordHash: "hashedpassword",
				Role:         domain.RoleAdmin,
				RegisteredAt: time.Now(),
			},
			expected: true,
		},
		{
			name: "Regular user",
			user: domain.User{
				Id:           "2",
				Email:        "test_user@email.com",
				PasswordHash: "hashedpassword",
				Role:         domain.RoleUser,
				RegisteredAt: time.Now(),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.user.IsAdmin()
			assert.Equal(t, tt.expected, result, "Expected IsAdmin to return %v for role %s", tt.expected, tt.user.Role)
		})
	}
}
