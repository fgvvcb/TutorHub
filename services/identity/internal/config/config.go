package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPPort int `env:"HTTP_PORT" envDefault:"8080"`

	Postgres PostgresConfig
	JWT      JWTConfig
}

type PostgresConfig struct {
	Host     string `env:"POSTGRES_HOST,required"`
	Port     int    `env:"POSTGRES_PORT" envDefault:"5432"`
	User     string `env:"POSTGRES_USER,required"`
	Password string `env:"POSTGRES_PASSWORD,required"`
	Database string `env:"POSTGRES_DB,required"`
	SSLMode  string `env:"POSTGRES_SSLMODE" envDefault:"disable"`
}

type JWTConfig struct {
	ActiveKID  string        `env:"JWT_ACTIVE_KID,required"`
	PrivateKey string        `env:"JWT_ACTIVE_PRIVATE_KEY,required"`
	VerifyKeys string        `env:"JWT_VERIFY_KEYS,required"`
	AccessTTL  time.Duration `env:"JWT_ACCESS_TTL" envDefault:"15m"`
	RefreshTTL time.Duration `env:"REFRESH_TOKEN_TTL" envDefault:"720h"`
}

func Load() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if cfg.HTTPPort < 1 || cfg.HTTPPort > 65535 {
		return nil, fmt.Errorf("invalid HTTP port")
	}

	if cfg.Postgres.Port < 1 || cfg.Postgres.Port > 65535 {
		return nil, fmt.Errorf("invalid PostgreSQL port")
	}

	if cfg.Postgres.Password == "" {
		return nil, fmt.Errorf("empty PostgreSQL password")
	}

	if cfg.JWT.AccessTTL <= 0 {
		return nil, fmt.Errorf("invalid access token TTL")
	}

	if cfg.JWT.RefreshTTL <= cfg.JWT.AccessTTL {
		return nil, fmt.Errorf("refresh TTL must exceed access TTL")
	}

	return &cfg, nil
}
