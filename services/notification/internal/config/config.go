package config

import (
	"errors"
	"strings"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPPort int `env:"HTTP_PORT" envDefault:"8080"`
	Postgres PostgresConfig
}

type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST,required"`
	Port     int    `env:"POSTGRES_PORT" envDefault:"5432"`
	User     string `env:"POSTGRES_USER,required"`
	Password string `env:"POSTGRES_PASSWORD,required"`
	Database string `env:"POSTGRES_DB,required"`
	SSLMode  string `env:"POSTGRES_SSLMODE" envDefault:"disable"`
}

func Load() (*Config, error) {
	var cfg Config
	if err := env.Parse(&cfg); err != nil {
		return nil, err
	}
	if cfg.HTTPPort < 1 || cfg.HTTPPort > 65535 {
		return nil, errors.New("invalid HTTP port")
	}
	pg := cfg.Postgres
	if pg.Port < 1 || pg.Port > 65535 {
		return nil, errors.New("invalid PostgreSQL port")
	}
	if strings.TrimSpace(pg.Host) == "" || strings.TrimSpace(pg.User) == "" ||
		strings.TrimSpace(pg.Database) == "" || pg.Password == "" {
		return nil, errors.New("incomplete PostgreSQL configuration")
	}
	return &cfg, nil
}
