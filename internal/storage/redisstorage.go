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

// CheckRateLimit checks if the IP has exceeded the rate limit
// Returns the current count and whether the limit is exceeded
func (r *RedisRepo) CheckRateLimit(ctx context.Context, ip string, limit int, window time.Duration) (int64, bool, error) {
	key := "ratelimit:" + ip
	
	// Increment the counter
	count, err := r.Client.Incr(ctx, key).Result()
	if err != nil {
		return 0, false, err
	}
	
	// Set expiration on first request
	if count == 1 {
		if err := r.Client.Expire(ctx, key, window).Err(); err != nil {
			return count, false, err
		}
	}
	
	exceeded := count > int64(limit)
	return count, exceeded, nil
}
