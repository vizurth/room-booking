package repository

import (
	"context"
	"errors"
	"fmt"
	"net"
	"os"
	"path/filepath"
	"time"

	trmpgx "github.com/avito-tech/go-transaction-manager/drivers/pgxv5/v2"
	"github.com/avito-tech/go-transaction-manager/trm/v2/manager"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/vizurth/test-backend-1-vizurth/internal/logger"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository/postgres"
	"go.uber.org/zap"
)

var (
	ErrMigrationsDirNotFound = errors.New("migrations directory not found")
)

type PostgresConfig struct {
	Host            string        `yaml:"host" env:"POSTGRES_HOST"`
	Port            string        `yaml:"port" env:"POSTGRES_PORT"`
	Username        string        `yaml:"user" env:"POSTGRES_USER"`
	Password        string        `yaml:"password" env:"POSTGRES_PASSWORD"`
	Database        string        `yaml:"dbname" env:"POSTGRES_DBNAME"`
	SSLMode         string        `yaml:"sslmode" env:"POSTGRES_SSLMODE"`
	MigrationsPath  string        `yaml:"migrations_path" env:"POSTGRES_MIGRATIONS_PATH"`
	MaxOpenConns    int32         `yaml:"max_open_conns" env:"POSTGRES_MAX_OPEN_CONNS"`
	MaxIdleConns    int32         `yaml:"max_idle_conns" env:"POSTGRES_MAX_IDLE_CONNS"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"POSTGRES_CONN_MAX_LIFETIME"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" env:"POSTGRES_CONN_MAX_IDLE_TIME"`
	Timeout         time.Duration `yaml:"timeout" env:"POSTGRES_TIMEOUT"`
}

func (c *PostgresConfig) GetConnString() string {
	hostPort := net.JoinHostPort(c.Host, c.Port)

	return fmt.Sprintf(
		"postgres://%s:%s@%s/%s?sslmode=%s",
		c.Username, c.Password, hostPort, c.Database, c.SSLMode,
	)
}

func NewPool(ctx context.Context, cfg PostgresConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.GetConnString())
	if err != nil {
		return nil, fmt.Errorf("failed to parse postgres config: %w", err)
	}

	poolCfg.MaxConns = cfg.MaxOpenConns
	poolCfg.MinConns = cfg.MaxIdleConns
	poolCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	poolCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime

	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

func NewRepositoryWithTxManager(ctx context.Context, cfg PostgresConfig) (*postgres.Repositories, *manager.Manager, error) {
	pool, err := NewPool(ctx, cfg)
	if err != nil {
		return nil, nil, fmt.Errorf("failed to create pool: %w", err)
	}

	if err := Migrate(ctx, cfg); err != nil {
		return nil, nil, fmt.Errorf("failed to migrate database: %w", err)
	}

	trManager := manager.Must(trmpgx.NewDefaultFactory(pool))
	repo := postgres.New(pool, trmpgx.DefaultCtxGetter)

	return repo, trManager, nil
}

func Migrate(ctx context.Context, cfg PostgresConfig) error {
	connString := cfg.GetConnString()
	log := logger.From(ctx)
	var migrationPath string

	if cfg.MigrationsPath != "" {
		if info, err := os.Stat(cfg.MigrationsPath); err == nil && info.IsDir() {
			migrationPath, err = filepath.Abs(cfg.MigrationsPath)
			if err != nil {
				return fmt.Errorf("failed to get absolute path for migrations: %w", err)
			}
			log.Info(ctx, "using migrations path from config", zap.String("path", migrationPath))
		}
	}
	if migrationPath == "" {
		migrationPaths := []string{"migrations", "./migrations", "../migrations", "../../migrations"}
		for _, path := range migrationPaths {
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				migrationPath, err = filepath.Abs(path)
				if err != nil {
					return fmt.Errorf("failed to get absolute path for migrations: %w", err)
				}
				log.Info(ctx, "found migrations directory", zap.String("path", migrationPath))

				break
			}
		}
	}
	if migrationPath == "" {
		return ErrMigrationsDirNotFound
	}
	m, err := migrate.New("file://"+migrationPath, connString)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	err = m.Up()
	if err != nil {
		if errors.Is(err, migrate.ErrNoChange) {
			log.Info(ctx, "no new migrations to apply")

			return nil
		}

		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Info(ctx, "migrated successfully")

	return nil
}
