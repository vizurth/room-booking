package domain_test

import (
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

func TestSchedule_Validate(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name     string
		schedule domain.Schedule
		wantErr  error
	}{
		{
			name: "Valid schedule",
			schedule: domain.Schedule{
				Id:         "1",
				RoomId:     "room1",
				DaysOfWeek: []time.Weekday{time.Monday, time.Wednesday},
				StartTime:  time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
				EndTime:    time.Date(0, time.January, 1, 10, 0, 0, 0, time.UTC),
			},
			wantErr: nil,
		},
		{
			name: "Invalid time range",
			schedule: domain.Schedule{
				Id:         "2",
				RoomId:     "room1",
				DaysOfWeek: []time.Weekday{time.Tuesday},
				StartTime:  time.Date(0, time.January, 1, 10, 0, 0, 0, time.UTC),
				EndTime:    time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
			},
			wantErr: domain.ErrInvalidTimeRange,
		},
		{
			name: "Duration too short",
			schedule: domain.Schedule{
				Id:         "3",
				RoomId:     "room1",
				DaysOfWeek: []time.Weekday{time.Wednesday},
				StartTime:  time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
				EndTime:    time.Date(0, time.January, 1, 9, 15, 0, 0, time.UTC),
			},
			wantErr: domain.ErrDurationTooShort,
		},
		{
			name: "No days specified",
			schedule: domain.Schedule{
				Id:         "4",
				RoomId:     "room1",
				DaysOfWeek: []time.Weekday{},
				StartTime:  time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
				EndTime:    time.Date(0, time.January, 1, 10, 0, 0, 0, time.UTC),
			},
			wantErr: domain.ErrNoDaysSpecified,
		},
		{
			name: "Invalid day of week",
			schedule: domain.Schedule{
				Id:         "5",
				RoomId:     "room1",
				DaysOfWeek: []time.Weekday{7}, // Invalid day
				StartTime:  time.Date(0, time.January, 1, 9, 0, 0, 0, time.UTC),
				EndTime:    time.Date(0, time.January, 1, 10, 0, 0, 0, time.UTC),
			},
			wantErr: domain.ErrInvalidDayOfWeek,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			err := tt.schedule.Validate()
			assert.Equal(t, tt.wantErr, err)
		})
	}
}
