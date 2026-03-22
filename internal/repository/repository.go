package repository

import (
	"context"
	"errors"
	"fmt"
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

// PostgresConfig содержит настройки для подключения к Postgres
type PostgresConfig struct {
	Host            string        `yaml:"host"        env:"POSTGRES_HOST"         env-default:"localhost"`
	Port            string        `yaml:"port"        env:"POSTGRES_PORT"         env-default:"5432"`
	Username        string        `yaml:"user"        env:"POSTGRES_USER"         env-default:"postgres"`
	Password        string        `yaml:"password"    env:"POSTGRES_PASSWORD"     env-default:"postgres"`
	Database        string        `yaml:"dbname"      env:"POSTGRES_DB"           env-default:"postgres"`
	SSLMode         string        `yaml:"sslmode"     env:"POSTGRES_SSL_MODE"     env-default:"disable"`
	MigrationsPath  string        `yaml:"migrations_path" env:"GOOSE_MIGRATION_DIR" env-default:"./migrations"`
	MaxOpenConns    int32         `yaml:"max_open_conns"    env:"PG_MAX_OPEN_CONNS"    env-default:"25"`
	MaxIdleConns    int32         `yaml:"max_idle_conns"    env:"PG_MAX_IDLE_CONNS"    env-default:"5"`
	ConnMaxLifetime time.Duration `yaml:"conn_max_lifetime" env:"PG_CONN_MAX_LIFETIME" env-default:"1h"`
	ConnMaxIdleTime time.Duration `yaml:"conn_max_idle_time" env:"PG_MAX_CONN_IDLE_TIME" env-default:"30m"`
	Timeout         time.Duration `yaml:"timeout"           env:"PG_TIMEOUT"           env-default:"5s"`
}

// GetConnString формирует строку подключения
func (c *PostgresConfig) GetConnString() string {
	return fmt.Sprintf(
		"postgres://%s:%s@%s:%s/%s?sslmode=%s",
		c.Username, c.Password, c.Host, c.Port, c.Database, c.SSLMode,
	)
}

// NewPool создаёт пул соединений с учётом всех параметров конфига
func NewPool(ctx context.Context, cfg PostgresConfig) (*pgxpool.Pool, error) {
	poolCfg, err := pgxpool.ParseConfig(cfg.GetConnString())
	if err != nil {
		return nil, fmt.Errorf("failed to parse postgres config: %w", err)
	}

	// Параметры пула
	poolCfg.MaxConns = cfg.MaxOpenConns
	poolCfg.MinConns = cfg.MaxIdleConns
	poolCfg.MaxConnLifetime = cfg.ConnMaxLifetime
	poolCfg.MaxConnIdleTime = cfg.ConnMaxIdleTime

	// Установка таймаута для подключения (через контекст)
	ctx, cancel := context.WithTimeout(ctx, cfg.Timeout)
	defer cancel()

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("failed to create connection pool: %w", err)
	}

	// Проверим, что db доступна
	if err = pool.Ping(ctx); err != nil {
		return nil, fmt.Errorf("failed to ping database: %w", err)
	}

	return pool, nil
}

// NewRepositoryWithTxManager создаёт репозиторий и транзакционный менеджер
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

// Migrate выполняет миграции используя golang-migrate
func Migrate(ctx context.Context, cfg PostgresConfig) error {
	connString := cfg.GetConnString()
	log := logger.GetLoggerFromCtx(ctx)
	var migrationPath string

	// Основной путь из конфига (если задан)
	if cfg.MigrationsPath != "" {
		if info, err := os.Stat(cfg.MigrationsPath); err == nil && info.IsDir() {
			migrationPath, _ = filepath.Abs(cfg.MigrationsPath)
		}
	}
	// fallback search
	if migrationPath == "" {
		migrationPaths := []string{"migrations", "./migrations", "../migrations", "../../migrations"}
		for _, path := range migrationPaths {
			if info, err := os.Stat(path); err == nil && info.IsDir() {
				migrationPath, _ = filepath.Abs(path)
				break
			}
		}
	}
	if migrationPath == "" {
		return fmt.Errorf("migrations directory not found")
	}
	m, err := migrate.New("file://"+migrationPath, connString)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	retries := 5
	for i := 0; i < retries; i++ {
		err = m.Up()
		if err == nil {
			break
		}
		log.Info(ctx, "migration failed, retrying...", zap.Error(err))
		time.Sleep(time.Duration(i+1) * time.Second)
	}
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	log.Info(ctx, "migrated successfully")
	return nil
}
