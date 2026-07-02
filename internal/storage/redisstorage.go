package storage

import (
	"context"
	"time"

	"gitgub.com/rikiisworking/url-shortener/internal/config"
	"github.com/redis/go-redis/v9"
)

type RedisRepo struct {
	Client *redis.Client
}

func NewRedisRepo(cfg config.Config) *RedisRepo {
	client := redis.NewClient(&redis.Options{
		Addr: cfg.RedisAddr,
	})

	return &RedisRepo{Client: client}
}

func (r *RedisRepo) Set(shortCode, originalURL string, expiration time.Duration) error {
	return r.Client.Set(context.Background(), shortCode, originalURL, expiration).Err()
}

func (r *RedisRepo) Get(shortCode string) (string, error) {
	return r.Client.Get(context.Background(), shortCode).Result()
}

func (r *RedisRepo) IncrementClick(shortCode string) error {
	return r.Client.Incr(context.Background(), shortCode+":clicks").Err()
}

// IncrementRate increments the counter at key and returns the new count. On the
// first increment of a window it sets the key's expiry, giving a fixed-window
// rate limit that resets after `window`.
func (r *RedisRepo) IncrementRate(ctx context.Context, key string, window time.Duration) (int64, error) {
	count, err := r.Client.Incr(ctx, key).Result()
	if err != nil {
		return 0, err
	}
	if count == 1 {
		if err := r.Client.Expire(ctx, key, window).Err(); err != nil {
			return count, err
		}
	}
	return count, nil
}
