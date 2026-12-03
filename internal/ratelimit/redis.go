package ratelimit

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
)

// The Lua script increments a counter and set expire
var incrementScript = redis.NewScript(`
	local count = redis.call("INCR", KEYS[1])

	if count == 1 then
		redis.call("EXPIRE", KEYS[1], ARGV[1])
	end

	return count
`)

type RedisLimiter struct {
	client *redis.Client
}

func NewRedisLimiter(client *redis.Client) *RedisLimiter {
	return &RedisLimiter{
		client: client,
	}
}

func (r *RedisLimiter) Allow(
	ctx context.Context,
	key string,
	limit int64,
	window time.Duration,
) (bool, error) {

	if key == "" || limit <= 0 || window < time.Second {
		return false, errors.New("invalid rate limit configuration")
	}

	windowSeconds := int64(window.Seconds())

	count, err := incrementScript.Run(
		ctx,
		r.client,
		[]string{key},
		windowSeconds,
	).Int64()

	if err != nil {
		return false, fmt.Errorf("check rate limit: %w", err)
	}

	return count <= limit, nil
}
