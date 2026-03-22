package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

func TestRoom_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		room     domain.Room
		expected error
	}{
		{
			name: "Valid room",
			room: domain.Room{
				Id:          "1",
				Name:        "Conference Room A",
				Description: "A large conference room with a projector",
				Capacity:    10,
			},
			expected: nil,
		},
		{
			name: "Invalid room with zero capacity",
			room: domain.Room{
				Id:          "2",
				Name:        "Small Meeting Room",
				Description: "A small meeting room with a whiteboard",
				Capacity:    0,
			},
			expected: domain.ErrInvalidCapacity,
		},
		{
			name: "Invalid room with negative capacity",
			room: domain.Room{
				Id:          "3",
				Name:        "Small Meeting Room",
				Description: "A small meeting room with a whiteboard",
				Capacity:    -5,
			},
			expected: domain.ErrInvalidCapacity,
		},
		{
			name: "Invalid room with empty name",
			room: domain.Room{
				Id:          "4",
				Name:        "",
				Description: "A room with no name",
				Capacity:    5,
			},
			expected: domain.ErrInvalidRoomName,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.room.Validate()
			assert.Equal(t, tt.expected, result, "Expected Validate to return %v for room name '%s' and capacity %d", tt.expected, tt.room.Name, tt.room.Capacity)
		})
	}
}
