package postgres

import (
	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"
)

type Repositories struct {
	User     domain.UserRepository
	Room     domain.RoomRepository
	Schedule domain.ScheduleRepository
	Slot     domain.SlotRepository
	Booking  domain.BookingRepository

	pool *pgxpool.Pool
}

func New(db *pgxpool.Pool, getter *trmpgx.CtxGetter) *Repositories {
	return &Repositories{
		User:     NewUserRepository(db, getter),
		Room:     NewRoomRepository(db, getter),
		Schedule: NewScheduleRepository(db, getter),
		Slot:     NewSlotRepository(db, getter),
		Booking:  NewBookingRepository(db, getter),

		pool: db,
	}
}

func (r *Repositories) Close() {
	if r.pool != nil {
		r.pool.Close()
	}
}
