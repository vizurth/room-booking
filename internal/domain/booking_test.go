package domain_test

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

func TestBooking_Cancel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		booking  domain.Booking
		expected bool
	}{
		{
			name: "Cancel active booking",
			booking: domain.Booking{
				Id:     "1",
				Status: domain.BookingStatusActive,
			},
			expected: true,
		},
		{
			name: "Cancel already canceled booking",
			booking: domain.Booking{
				Id:     "2",
				Status: domain.BookingStatusCanceled,
			},
			expected: false,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.booking.Cancel()
			assert.Equal(t, tt.expected, result)
		})
	}
}

func TestBooking_IsOwnedBy(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		booking  domain.Booking
		userId   string
		expected bool
	}{
		{
			name: "Booking owned by user",
			booking: domain.Booking{
				Id:     "1",
				UserId: "user1",
			},
			userId:   "user1",
			expected: true,
		},
		{
			name: "Booking not owned by user",
			booking: domain.Booking{
				Id:     "2",
				UserId: "user2",
			},
			userId:   "user1",
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.booking.IsOwnedBy(tt.userId)
			assert.Equal(t, tt.expected, result)
		})
	}
}
