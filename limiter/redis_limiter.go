package limiter

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RedisLimiter struct {
	client *redis.Client
	limit  int64
	window int
}

func NewRedisLimiter(client *redis.Client, limit int64, window int) *RedisLimiter {
	return &RedisLimiter{
		client: client,
		limit:  limit,
		window: window,
	}
}

func (rl *RedisLimiter) Allow(ctx context.Context, ip string) bool {
	key := "rate_limit:" + ip

	count, err := rl.client.Incr(ctx, key).Result()
	if err != nil {
		return true
	}

	if count == 1 {
		rl.client.Expire(ctx, key, time.Duration(rl.window)*time.Second)
	}

	if count > rl.limit {
		return false
	}
	return true
}
