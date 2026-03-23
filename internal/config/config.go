package config

import (
	"errors"
	"fmt"
	"net"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository"
)

var (
	ErrConfigNotFound = errors.New("config file not found: set CONFIG_PATH or place config.yaml in ./configs/")
)

type Config struct {
	Server   HTTPConfig                `yaml:"http"`
	Postgres repository.PostgresConfig `yaml:"postgres"`
}

type HTTPConfig struct {
	Host    string `yaml:"host" env:"HTTP_HOST"`
	Port    string `yaml:"port" env:"HTTP_PORT"`
	Timeout struct {
		Server time.Duration `yaml:"server" env:"HTTP_TIMEOUT_SERVER"`
		Write  time.Duration `yaml:"write" env:"HTTP_TIMEOUT_WRITE"`
		Read   time.Duration `yaml:"read" env:"HTTP_TIMEOUT_READ"`
		Idle   time.Duration `yaml:"idle" env:"HTTP_TIMEOUT_IDLE"`
	} `yaml:"timeout"`
}

func New() (*Config, error) {
	var cfg Config

	configPath := os.Getenv("CONFIG_PATH")
	if configPath == "" {
		candidates := []string{
			"./config/config.yaml",
			"config/config.yaml",
			"../config/config.yaml",
			"../../config/config.yaml",
		}
		for _, path := range candidates {
			if _, err := os.Stat(path); err == nil {
				configPath = path

				break
			}
		}
	}

	yamlFound := false
	if configPath != "" {
		if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
			return nil, fmt.Errorf("error reading config %q: %w", configPath, err)
		}
		yamlFound = true
	}

	if err := cleanenv.ReadEnv(&cfg); err != nil {
		return nil, fmt.Errorf("error reading config from env: %w", err)
	}

	if !yamlFound {
		if cfg.Server.Host == "" && cfg.Server.Port == "" && cfg.Postgres.Host == "" {
			return nil, errors.New("config not found in file or env: set CONFIG_PATH, create config.yaml or set all required env vars")
		}
	}

	return &cfg, nil
}

func (h *HTTPConfig) GetAddr() string {
	host, port := h.Host, h.Port
	if host == "" {
		host = "0.0.0.0"
	}
	if port == "" {
		port = "8080"
	}

	return net.JoinHostPort(host, port)
}
