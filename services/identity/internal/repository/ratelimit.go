package repository

import (
	"context"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

var rateLimitScript = redis.NewScript(`
	local count = redis.call("INCR", KEYS[1])

	if count == 1 then
		redis.call("PEXPIRE", KEYS[1], ARGV[1])
	end

	if count > tonumber(ARGV[2]) then
		return math.max(1, redis.call("PTTL", KEYS[1]))
	end

	return 0
`)

type RedisRateLimiter struct {
	client *redis.Client
	window time.Duration
}

func NewRedisRateLimiter(
	client *redis.Client,
	window time.Duration,
) *RedisRateLimiter {
	return &RedisRateLimiter{
		client: client,
		window: window,
	}
}

func (l *RedisRateLimiter) Allow(
	ctx context.Context,
	operation string,
	identifier string,
	limit int,
) (time.Duration, error) {
	ctx, cancel := context.WithTimeout(ctx, time.Second)
	defer cancel()

	key := fmt.Sprintf(
		"tutorhub:identity:ratelimit:%s:%s",
		operation,
		identifier,
	)

	retryMS, err := rateLimitScript.Run(
		ctx,
		l.client,
		[]string{key},
		l.window.Milliseconds(),
		limit,
	).Int64()

	if err != nil {
		return 0, fmt.Errorf("check rate limit: %w", err)
	}

	return time.Duration(retryMS) * time.Millisecond, nil
}
