package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

func TestSlot_IsPast(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		slot     *domain.Slot
		expected bool
	}{
		{
			name: "Slot in the past",
			slot: &domain.Slot{
				StartTime: time.Now().Add(-1 * time.Hour),
			},
			expected: true,
		},
		{
			name: "Slot in the future",
			slot: &domain.Slot{
				StartTime: time.Now().Add(1 * time.Hour),
			},
			expected: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			result := tt.slot.IsPast(time.Now())
			if result != tt.expected {
				t.Errorf("Expected IsPast to return %v, got %v", tt.expected, result)
			}
		})
	}
}

func TestSlot_Book(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		slot    *domain.Slot
		wantErr error
	}{
		{
			name: "Book available slot",
			slot: &domain.Slot{
				IsAvailable: true,
			},
			wantErr: nil,
		},
		{
			name: "Book occupied slot",
			slot: &domain.Slot{
				IsAvailable: false,
			},
			wantErr: domain.ErrSlotOccupied,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.slot.Book()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}

func TestSlot_Cancel(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		slot *domain.Slot
	}{
		{
			name: "Cancel booked slot",
			slot: &domain.Slot{
				IsAvailable: false,
			},
		},
		{
			name: "Cancel already available slot",
			slot: &domain.Slot{
				IsAvailable: true,
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			tt.slot.Cancel()
			assert.True(t, tt.slot.IsAvailable, "Expected slot to be available after cancellation")
		})
	}
}
