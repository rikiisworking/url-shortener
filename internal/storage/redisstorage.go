package storage

import (
	"context"
	"time"

	"gitgub.com/rikiisworking/url-shortener/internal/config"
	"github.com/redis/go-redis/v9"
)

var rateLimitScript = redis.NewScript(`
local current = redis.call('INCR', KEYS[1])
if current == 1 then
  redis.call('EXPIRE', KEYS[1], ARGV[1])
end
return current
`)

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

func (r *RedisRepo) IncrementRateLimit(ctx context.Context, key string, window time.Duration) (int64, error) {
	return rateLimitScript.Run(ctx, r.Client, []string{key}, int(window.Seconds())).Int64()
}
