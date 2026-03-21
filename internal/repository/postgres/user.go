package postgres

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"        // Для pgx.ErrNoRows
	"github.com/jackc/pgx/v5/pgconn" // Для *pgconn.PgError (коды ошибок Postgres)
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/domain"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
)

type userRepository struct {
	pool   *pgxpool.Pool
	getter *trmpgx.CtxGetter
}

func NewUserRepository(pool *pgxpool.Pool, getter *trmpgx.CtxGetter) domain.UserRepository {
	return &userRepository{
		pool:   pool,
		getter: getter,
	}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	conn := r.getter.DefaultTrOrDB(ctx, r.pool)

	query := `
		INSERT INTO users (id, email, password_hash, role, registered_at) 
		VALUES ($1, $2, $3, $4, $5)
	`

	row := conn.QueryRow(ctx, query, user.Id, user.Email, user.PasswordHash, user.Role, user.RegisteredAt)
	err := row.Scan(&user.Id, &user.Email, &user.PasswordHash, &user.Role, &user.RegisteredAt)

	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return domain.ErrUserAlreadyExists
		}
		return err
	}

	return nil
}

func (r *userRepository) GetById(ctx context.Context, id string) (*domain.User, error) {
	return r.getByField(ctx, "id", id)
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.getByField(ctx, "email", email)
}

func (r *userRepository) getByField(ctx context.Context, field string, value any) (*domain.User, error) {
	conn := r.getter.DefaultTrOrDB(ctx, r.pool)

	query := fmt.Sprintf("SELECT id, email, password_hash, role, registered_at FROM users WHERE %s = $1", field)

	row := conn.QueryRow(ctx, query, value)

	var user domain.User
	err := row.Scan(&user.Id, &user.Email, &user.PasswordHash, &user.Role, &user.RegisteredAt)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return nil, domain.ErrUserNotFound
		}
		return nil, err
	}

	return &user, nil
}
