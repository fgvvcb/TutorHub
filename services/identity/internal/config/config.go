package config

import (
	"fmt"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPPort int `env:"HTTP_PORT" envDefault:"8080"`

	Postgres  PostgresConfig
	JWT       JWTConfig
	Redis     RedisConfig
	RateLimit RateLimitConfig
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

type RedisConfig struct {
	Host     string `env:"REDIS_HOST" envDefault:"localhost"`
	Port     int    `env:"REDIS_PORT" envDefault:"6379"`
	Password string `env:"REDIS_PASSWORD,required"`
	DB       int    `env:"REDIS_DB" envDefault:"0"`
}

type RateLimitConfig struct {
	Login    int           `env:"LOGIN_RATE_LIMIT" envDefault:"5"`
	Register int           `env:"REGISTER_RATE_LIMIT" envDefault:"3"`
	Refresh  int           `env:"REFRESH_RATE_LIMIT" envDefault:"15"`
	Window   time.Duration `env:"RATE_LIMIT_WINDOW" envDefault:"1m"`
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

	if c.Postgres.Password == "" {
		return fmt.Errorf("empty PostgreSQL password")
	}

	if c.JWT.AccessTTL <= 0 {
		return fmt.Errorf("invalid access token TTL")
	}

	if c.JWT.RefreshTTL <= c.JWT.AccessTTL {
		return fmt.Errorf("refresh TTL must exceed access TTL")
	}

	if c.Redis.Host == "" || c.Redis.Password == "" {
		return fmt.Errorf("invalid Redis configuration")
	}

	if c.Redis.Port < 1 || c.Redis.Port > 65535 || c.Redis.DB < 0 {
		return fmt.Errorf("invalid Redis connection parameters")
	}

	if c.RateLimit.Login < 1 ||
		c.RateLimit.Register < 1 ||
		c.RateLimit.Refresh < 1 {
		return fmt.Errorf("invalid rate limit")
	}

	if c.RateLimit.Window < time.Second {
		return fmt.Errorf("invalid rate limit window")
	}

	return nil
}
