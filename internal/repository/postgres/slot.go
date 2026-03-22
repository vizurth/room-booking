package postgres

import (
	"context"
	"errors"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type slotRepository struct {
	pool   *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewSlotRepository(pool *pgxpool.Pool, getter *trmpgx.CtxGetter) domain.SlotRepository {
	return &slotRepository{
		pool:   pool,
		getter: getter,
	}
}

func (s *slotRepository) CreateBulk(ctx context.Context, slots []*domain.Slot) error {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)

	batch := &pgx.Batch{}

	query := `
		INSERT INTO slots (id, room_id, start_time, end_time, is_available)
		VALUES ($1, $2, $3, $4, $5)
		ON CONFLICT (room_id, start_time) DO NOTHING
	`

	for _, slot := range slots {
		batch.Queue(query, slot.Id, slot.RoomId, slot.StartTime, slot.EndTime, slot.IsAvailable)
	}

	br := conn.SendBatch(ctx, batch)
	defer func() {
		if err := br.Close(); err != nil {
			panic(err)
		}
	}()
	for range slots {
		if _, err := br.Exec(); err != nil {
			return err
		}
	}

	return nil
}

func (s *slotRepository) GetAvailableByRoomAndTime(ctx context.Context, roomId string, date time.Time) ([]*domain.Slot, error) {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)

	startOfDay := time.Date(date.Year(), date.Month(), date.Day(), 0, 0, 0, 0, time.UTC)
	endOfDay := startOfDay.Add(24 * time.Hour)

	query := `
		SELECT id, room_id, start_time, end_time, is_available
		FROM slots 
		WHERE room_id = $1 
			AND start_time >= $2 
			AND end_time <= $3 
			AND is_available = true
		ORDER BY start_time ASC
	`

	rows, err := conn.Query(ctx, query, roomId, startOfDay, endOfDay)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var slots []*domain.Slot
	for rows.Next() {
		var slot domain.Slot
		if err := rows.Scan(&slot.Id, &slot.RoomId, &slot.StartTime, &slot.EndTime, &slot.IsAvailable); err != nil {
			return nil, err
		}
		slots = append(slots, &slot)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return slots, nil
}

func (s *slotRepository) GetById(ctx context.Context, slotId string) (*domain.Slot, error) {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)
	query := `
		SELECT id, room_id, start_time, end_time, is_available
		FROM slots 
		WHERE id = $1
	`

	row := conn.QueryRow(ctx, query, slotId)

	var slot domain.Slot
	err := row.Scan(&slot.Id, &slot.RoomId, &slot.StartTime, &slot.EndTime, &slot.IsAvailable)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrSlotNotFound
		}

		return nil, err
	}

	return &slot, nil
}

func (s *slotRepository) Update(ctx context.Context, slot *domain.Slot) error {
	conn := s.getter.DefaultTrOrDB(ctx, s.pool)
	query := `
		UPDATE slots 
		SET is_available = $1
		WHERE id = $2
	`

	_, err := conn.Exec(ctx, query, slot.IsAvailable, slot.Id)
	if err != nil {
		return err
	}

	return nil
}
