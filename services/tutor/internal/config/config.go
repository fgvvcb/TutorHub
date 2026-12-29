package config

import (
	"fmt"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPPort int `env:"HTTP_PORT" envDefault:"8080"`

	Postgres PostgresConfig
	JWT      JWTConfig
	Redis    RedisConfig
	Cache    CacheConfig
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
	VerifyKeys string `env:"JWT_VERIFY_KEYS,required"`
}

type RedisConfig struct {
	Host     string `env:"REDIS_HOST" envDefault:"localhost"`
	Port     int    `env:"REDIS_PORT" envDefault:"6379"`
	Password string `env:"REDIS_PASSWORD,required"`
	DB       int    `env:"REDIS_DB" envDefault:"0"`
}

type CacheConfig struct {
	ProfileTTL time.Duration `env:"TUTOR_PROFILE_CACHE_TTL" envDefault:"10m"`
	SearchTTL  time.Duration `env:"TUTOR_SEARCH_CACHE_TTL" envDefault:"60s"`
}

func Load() (*Config, error) {
	var cfg Config

	if err := env.Parse(&cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	if err := cfg.validate(); err != nil {
		return nil, fmt.Errorf("validate config: %w", err)
	}

	return &cfg, nil
}

func (c *Config) validate() error {
	if c.HTTPPort < 1 || c.HTTPPort > 65535 {
		return fmt.Errorf("invalid HTTP port")
	}

	if c.Postgres.Port < 1 || c.Postgres.Port > 65535 {
		return fmt.Errorf("invalid PostgreSQL port")
	}

	if c.Postgres.Host == "" ||
		c.Postgres.User == "" ||
		c.Postgres.Password == "" ||
		c.Postgres.Database == "" {
		return fmt.Errorf("incomplete PostgreSQL configuration")
	}

	if strings.TrimSpace(c.JWT.VerifyKeys) == "" {
		return fmt.Errorf("empty JWT verification keys")
	}

	if c.Redis.Host == "" || c.Redis.Password == "" {
		return fmt.Errorf("invalid Redis configuration")
	}

	if c.Redis.Port < 1 ||
		c.Redis.Port > 65535 ||
		c.Redis.DB < 0 {
		return fmt.Errorf("invalid Redis connection parameters")
	}

	if c.Cache.ProfileTTL <= 0 {
		return fmt.Errorf("invalid profile cache TTL")
	}

	if c.Cache.SearchTTL <= 0 {
		return fmt.Errorf("invalid search cache TTL")
	}

	return nil
}
