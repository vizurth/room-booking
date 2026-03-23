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

type bookingRepository struct {
	pool   *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewBookingRepository(pool *pgxpool.Pool, getter *trmpgx.CtxGetter) domain.BookingRepository {
	return &bookingRepository{
		pool:   pool,
		getter: getter,
	}
}

func (b *bookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	conn := b.getter.DefaultTrOrDB(ctx, b.pool)

	query := `
		INSERT INTO bookings (id, slot_id, user_id, status, conference_link, created_at)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	var confLink *string
	if booking.ConferenceLink != "" {
		confLink = &booking.ConferenceLink
	}

	_, err := conn.Exec(ctx, query,
		booking.Id,
		booking.SlotId,
		booking.UserId,
		booking.Status,
		confLink,
		booking.CreatedAt,
	)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == pgErrorUniqueViolation {
			return domain.ErrSlotAlreadyBooked
		}

		return err
	}

	return nil
}

func (b *bookingRepository) GetByID(ctx context.Context, id string) (*domain.Booking, error) {
	conn := b.getter.DefaultTrOrDB(ctx, b.pool)

	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at 
		FROM bookings 
		WHERE id = $1
	`

	var booking domain.Booking
	var confLink *string

	err := conn.QueryRow(ctx, query, id).Scan(
		&booking.Id,
		&booking.SlotId,
		&booking.UserId,
		&booking.Status,
		&confLink,
		&booking.CreatedAt,
	)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrBookingNotFound
		}

		return nil, err
	}

	if confLink != nil {
		booking.ConferenceLink = *confLink
	}

	return &booking, nil
}

func (b *bookingRepository) Update(ctx context.Context, booking *domain.Booking) error {
	conn := b.getter.DefaultTrOrDB(ctx, b.pool)

	query := `
		UPDATE bookings 
		SET status = $1 
		WHERE id = $2
	`

	cmd, err := conn.Exec(ctx, query, booking.Status, booking.Id)
	if err != nil {
		return err
	}

	if cmd.RowsAffected() == 0 {
		return domain.ErrBookingNotFound
	}

	return nil
}

func (b *bookingRepository) GetFutureByUserID(ctx context.Context, userID string, now time.Time) ([]*domain.Booking, error) {
	conn := b.getter.DefaultTrOrDB(ctx, b.pool)

	query := `
		SELECT b.id, b.slot_id, b.user_id, b.status, b.conference_link, b.created_at
		FROM bookings b
		INNER JOIN slots s ON b.slot_id = s.id
		WHERE b.user_id = $1 AND s.start_time > $2
		ORDER BY s.start_time ASC
	`

	rows, err := conn.Query(ctx, query, userID, now)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*domain.Booking

	for rows.Next() {
		var booking domain.Booking
		var confLink *string

		err = rows.Scan(
			&booking.Id,
			&booking.SlotId,
			&booking.UserId,
			&booking.Status,
			&confLink,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if confLink != nil {
			booking.ConferenceLink = *confLink
		}

		bookings = append(bookings, &booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (b *bookingRepository) GetAll(ctx context.Context, limit, offset int) ([]*domain.Booking, error) {
	conn := b.getter.DefaultTrOrDB(ctx, b.pool)

	query := `
		SELECT id, slot_id, user_id, status, conference_link, created_at
		FROM bookings
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := conn.Query(ctx, query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var bookings []*domain.Booking

	for rows.Next() {
		var booking domain.Booking
		var confLink *string

		err = rows.Scan(
			&booking.Id,
			&booking.SlotId,
			&booking.UserId,
			&booking.Status,
			&confLink,
			&booking.CreatedAt,
		)
		if err != nil {
			return nil, err
		}

		if confLink != nil {
			booking.ConferenceLink = *confLink
		}

		bookings = append(bookings, &booking)
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	return bookings, nil
}

func (b *bookingRepository) GetTotalCount(ctx context.Context) (int, error) {
	conn := b.getter.DefaultTrOrDB(ctx, b.pool)

	query := `SELECT COUNT(*) FROM bookings`

	var count int
	err := conn.QueryRow(ctx, query).Scan(&count)
	if err != nil {
		return 0, err
	}

	return count, nil
}
