package postgres

import (
	"context"
	"errors"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type scheduleRepository struct {
	pool   *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewScheduleRepository(pool *pgxpool.Pool, getter *trmpgx.CtxGetter) domain.ScheduleRepository {
	return &scheduleRepository{
		pool:   pool,
		getter: getter,
	}
}

func (s *scheduleRepository) Create(ctx context.Context, schedule *domain.Schedule) (*domain.Schedule, error) {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)
	query := `
		INSERT INTO schedules (id, room_id, days_of_week, start_time, end_time) VALUES ($1, $2, $3, $4, $5)
	`

	daysInt16 := make([]int16, len(schedule.DaysOfWeek))
	for i, d := range schedule.DaysOfWeek {
		if d == time.Sunday {
			daysInt16[i] = 7
		} else {
			daysInt16[i] = int16(d)
		}
	}
	_, err := conn.Exec(ctx, query, schedule.Id, schedule.RoomId, daysInt16, schedule.StartTime, schedule.EndTime)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgErrorUniqueViolation {
			return nil, domain.ErrScheduleAlreadyExists
		}

		return nil, err
	}

	return schedule, nil
}

func (s *scheduleRepository) GetByRoomId(ctx context.Context, roomId string) (*domain.Schedule, error) {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)

	query := `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules WHERE room_id = $1`

	row := conn.QueryRow(ctx, query, roomId)

	var schedule domain.Schedule
	var daysFromDB []int
	if err := row.Scan(&schedule.Id, &schedule.RoomId, &daysFromDB, &schedule.StartTime, &schedule.EndTime); err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrScheduleNotFound
		}

		return nil, err
	}

	schedule.DaysOfWeek = make([]time.Weekday, len(daysFromDB))
	for i, d := range daysFromDB {
		if d == 7 {
			schedule.DaysOfWeek[i] = time.Sunday
		} else {
			schedule.DaysOfWeek[i] = time.Weekday(d)
		}
	}

	return &schedule, nil
}

func (s *scheduleRepository) GetAll(ctx context.Context) ([]*domain.Schedule, error) {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)

	query := `SELECT id, room_id, days_of_week, start_time, end_time FROM schedules`

	rows, err := conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var schedules []*domain.Schedule
	for rows.Next() {
		var schedule domain.Schedule
		var daysFromDB []int16
		if err := rows.Scan(&schedule.Id, &schedule.RoomId, &daysFromDB, &schedule.StartTime, &schedule.EndTime); err != nil {
			return nil, err
		}

		schedule.DaysOfWeek = make([]time.Weekday, len(daysFromDB))
		for i, d := range daysFromDB {
			if d == 7 {
				schedule.DaysOfWeek[i] = time.Sunday
			} else {
				schedule.DaysOfWeek[i] = time.Weekday(d)
			}
		}

		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}
