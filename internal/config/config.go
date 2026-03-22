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
	Host    string `yaml:"host"`
	Port    string `yaml:"port"`
	Timeout struct {
		Server time.Duration `yaml:"server"`
		Write  time.Duration `yaml:"write"`
		Read   time.Duration `yaml:"read"`
		Idle   time.Duration `yaml:"idle"`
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

	if configPath == "" {
		return nil, ErrConfigNotFound
	}

	if err := cleanenv.ReadConfig(configPath, &cfg); err != nil {
		return nil, fmt.Errorf("error reading config %q: %w", configPath, err)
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
