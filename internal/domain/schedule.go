package domain

import (
	"context"
	"errors"
	"sort"
	"time"
)

var (
	ErrScheduleAlreadyExists = errors.New("schedule for this room already exists and cannot be changed")
	ErrInvalidTimeRange      = errors.New("start time must be before end time")
	ErrDurationTooShort      = errors.New("schedule duration must be at least 30 minutes")
	ErrNoDaysSpecified       = errors.New("at least one day of the week must be specified")
	ErrInvalidDayOfWeek      = errors.New("invalid day of the week (must be 0-6)")
	ErrScheduleNotFound      = errors.New("schedule not found")
)

type Schedule struct {
	Id         string
	RoomId     string
	DaysOfWeek []time.Weekday

	StartTime time.Time
	EndTime   time.Time
}

func (s *Schedule) NormalizeDays() {
	unique := make(map[time.Weekday]struct{}, len(s.DaysOfWeek))
	for _, d := range s.DaysOfWeek {
		unique[d] = struct{}{}
	}

	s.DaysOfWeek = make([]time.Weekday, 0, len(unique))
	for d := range unique {
		s.DaysOfWeek = append(s.DaysOfWeek, d)
	}

	sort.Slice(s.DaysOfWeek, func(i, j int) bool {
		return s.DaysOfWeek[i] < s.DaysOfWeek[j]
	})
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
