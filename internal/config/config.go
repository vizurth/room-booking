package config

import (
	"fmt"
	"net"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
)

type Config struct {
	Server   HTTPConfig     `yaml:"server"`
	Postgres PostgresConfig `yaml:"postgres"`
}

type HTTPConfig struct {
	Host    string `yaml:"host"`
	Port    string `yaml:"port"`
	Timeout struct {
		Server time.Duration `yaml:"server"`
		Write  time.Duration `yaml:"write"`
		Read   time.Duration `yaml:"read"`
		Idle   time.Duration `yaml:"idle"`
	} `yaml:"timeout"`
}

type PostgresConfig struct {
	Host           string `env:"POSTGRES_HOST"       env-default:"localhost"`
	Port           string `env:"POSTGRES_PORT"       env-default:"5432"`
	Username       string `env:"POSTGRES_USER"       env-default:"postgres"`
	Password       string `env:"POSTGRES_PASSWORD"   env-default:"postgres"`
	Database       string `env:"POSTGRES_DB"         env-default:"postgres"`
	SSLMode        string `env:"POSTGRES_SSL_MODE"   env-default:"disable"`
	MigrationsPath string `env:"GOOSE_MIGRATION_DIR" env-default:"./migrations"`

	MaxOpenConns    int32         `env-default:"25"  yaml:"max_open_conns"`
	MaxIdleConns    int32         `env-default:"5"   yaml:"max_idle_conns"`
	ConnMaxLifetime time.Duration `env-default:"1h"  yaml:"conn_max_lifetime"`
	ConnMaxIdleTime time.Duration `env-default:"30m" yaml:"conn_max_idle_time"`
	Timeout         time.Duration `env-default:"5s"  yaml:"timeout"`
}

func New() (*Config, error) {
	var cfg Config

	// Приоритет: переменная окружения
	configPath := os.Getenv("CONFIG_PATH")

	if configPath == "" {
		// Ищем config.yaml в нескольких местах для совместимости с тестами и Docker
		candidates := []string{
			"./configs/config.yaml",
			"configs/config.yaml",
			"../configs/config.yaml",
			"../../configs/config.yaml",
		}
		for _, path := range candidates {
			if _, err := os.Stat(path); err == nil {
				configPath = path
				break
			}
		}
	}

	if configPath == "" {
		return nil, fmt.Errorf("config file not found: set CONFIG_PATH or place config.yaml in ./configs/")
	}

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("error reading config %q: %w", configPath, err)
	}
	return &cfg, nil
}

func (h *HTTPConfig) GetAddr() string {
	return net.JoinHostPort(h.Host, h.Port)
}
