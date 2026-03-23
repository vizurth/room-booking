package postgres

import (
	"context"
	"errors"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type roomRepository struct {
	pool   *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewRoomRepository(pool *pgxpool.Pool, getter *trmpgx.CtxGetter) domain.RoomRepository {
	return &roomRepository{
		pool:   pool,
		getter: getter,
	}
}

func (r *roomRepository) Create(ctx context.Context, room *domain.Room) error {
	conn := r.getter.DefaultTrOrDB(ctx, r.pool)
	query := `
		INSERT INTO rooms (id, name, description, capacity, created_at) VALUES ($1, $2, $3, $4, $5)
	`

	_, err := conn.Exec(ctx, query, room.Id, room.Name, room.Description, room.Capacity, room.CreatedAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgErrorUniqueViolation {
			return domain.ErrRoomAlreadyExists
		}

		return err
	}

	return nil
}

func (r *roomRepository) GetAll(ctx context.Context) ([]*domain.Room, error) {
	conn := r.getter.DefaultTrOrDB(ctx, r.pool)
	query := `SELECT id, name, description, capacity, created_at FROM rooms`

	rows, err := conn.Query(ctx, query)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var rooms []*domain.Room
	for rows.Next() {
		var room domain.Room
		if err := rows.Scan(&room.Id, &room.Name, &room.Description, &room.Capacity, &room.CreatedAt); err != nil {
			return nil, err
		}
		rooms = append(rooms, &room)
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	return rooms, nil
}
