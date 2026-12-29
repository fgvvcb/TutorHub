package database

import (
	"net"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"

	"tutorhub/tutor/internal/config"
)

func NewRedis(cfg config.RedisConfig) *redis.Client {
	return redis.NewClient(&redis.Options{
		Addr: net.JoinHostPort(
			cfg.Host,
			strconv.Itoa(cfg.Port),
		),

		Password: cfg.Password,
		DB:       cfg.DB,

		DialTimeout:  300 * time.Millisecond,
		ReadTimeout:  200 * time.Millisecond,
		WriteTimeout: 200 * time.Millisecond,
		PoolTimeout:  300 * time.Millisecond,

		ContextTimeoutEnabled: true,

		MaxRetries: -1,

		PoolSize: 10,
	})
}
