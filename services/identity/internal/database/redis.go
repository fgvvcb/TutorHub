package database

import (
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"tutorhub/identity/internal/config"
)

func NewRedis(cfg config.RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: net.JoinHostPort(
			cfg.Host,
			strconv.Itoa(cfg.Port),
		),

		Password: cfg.Password,
		DB:       cfg.DB,

		DialTimeout:  2 * time.Second,
		ReadTimeout:  time.Second,
		WriteTimeout: time.Second,

		ContextTimeoutEnabled: true,
		MaxRetries:            -1,
	})
}
