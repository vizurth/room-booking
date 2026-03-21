package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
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

	err := conn.QueryRow(ctx, query,
		schedule.Id,
		schedule.RoomId,
		schedule.DaysOfWeek,
		schedule.StartTime,
		schedule.EndTime,
	).Scan(
		&schedule.Id,
		&schedule.RoomId,
		&schedule.DaysOfWeek,
		&schedule.StartTime,
		&schedule.EndTime,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return nil, domain.ErrScheduleAlreadyExists
		}
		return nil, err
	}

	return schedule, nil
}

func (s *scheduleRepository) GetByRoomId(ctx context.Context, roomId string) (*domain.Schedule, error) {
	panic("implement me")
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
		if err = rows.Scan(&schedule.Id, &schedule.RoomId, &schedule.DaysOfWeek, &schedule.StartTime, &schedule.EndTime); err != nil {
			return nil, err
		}
		schedules = append(schedules, &schedule)
	}

	return schedules, nil
}
