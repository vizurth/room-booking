package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrScheduleAlreadyExists  = errors.New("schedule for this room already exists and cannot be changed")
	ErrInvalidTimeRange       = errors.New("start time must be before end time")
	ErrDurationTooShort       = errors.New("schedule duration must be at least 30 minutes")
	ErrNoDaysSpecified        = errors.New("at least one day of the week must be specified")
	ErrInvalidDayOfWeek       = errors.New("invalid day of the week (must be 0-6)")
	ErrScheduleNotFound       = errors.New("schedule not found")
	ErrStartTimeBeforeEndTime = errors.New("start time must be before end time")
)

type Schedule struct {
	Id         string
	RoomId     string
	DaysOfWeek []time.Weekday

	StartTime time.Time
	EndTime   time.Time
}

func (s *Schedule) Validate() error {
	if len(s.DaysOfWeek) == 0 {
		return ErrNoDaysSpecified
	}

	for _, day := range s.DaysOfWeek {
		if day < time.Sunday || day > time.Saturday {
			return ErrInvalidDayOfWeek
		}
	}

	startHour, startMin, _ := s.StartTime.Clock()
	endHour, endMin, _ := s.EndTime.Clock()

	startMinutesFromMidnight := startHour*60 + startMin
	endMinutesFromMidnight := endHour*60 + endMin

	if startMinutesFromMidnight >= endMinutesFromMidnight {
		return ErrInvalidTimeRange
	}

	if endMinutesFromMidnight-startMinutesFromMidnight < 30 {
		return ErrDurationTooShort
	}

	return nil
}

type ScheduleRepository interface {
	Create(ctx context.Context, schedule *Schedule) (*Schedule, error)
	GetByRoomId(ctx context.Context, roomId string) (*Schedule, error)
	GetAll(ctx context.Context) ([]*Schedule, error)
}

type ScheduleUseCase interface {
	CreateSchedule(ctx context.Context, roomId string, daysOfWeek []time.Weekday, startTime, endTime string) (*Schedule, error)
}
