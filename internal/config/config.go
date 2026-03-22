package config

import (
	"fmt"
	"net"
	"os"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/vizurth/test-backend-1-vizurth/internal/repository"
)

type Config struct {
	Server   HTTPConfig                `yaml:"server"`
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
