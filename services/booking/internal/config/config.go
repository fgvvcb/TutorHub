package config

import (
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/caarlos0/env/v11"
)

type Config struct {
	HTTPPort int `env:"HTTP_PORT" envDefault:"8080"`

	Postgres PostgresConfig
	JWT      JWTConfig
	Booking  BookingConfig

	TutorURL string `env:"TUTOR_URL,required"`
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

type BookingConfig struct {
	PendingTTL time.Duration `env:"BOOKING_PENDING_TTL" envDefault:"24h"`
	MinLead    time.Duration `env:"BOOKING_MIN_LEAD" envDefault:"2h"`
	RateLimit  int           `env:"BOOKING_RATE_LIMIT" envDefault:"60"`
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

	u, err := url.Parse(c.TutorURL)
	if err != nil ||
		u.Host == "" ||
		(u.Scheme != "http" && u.Scheme != "https") {
		return fmt.Errorf("invalid Tutor URL")
	}

	if c.Booking.PendingTTL <= 0 {
		return fmt.Errorf("invalid booking pending TTL")
	}

	if c.Booking.MinLead < 0 {
		return fmt.Errorf("invalid booking minimum lead time")
	}

	if c.Booking.RateLimit < 1 {
		return fmt.Errorf("invalid booking rate limit")
	}

	return nil
}
