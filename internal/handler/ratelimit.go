package handler

import (
	"fmt"
	"time"

	"gitgub.com/rikiisworking/url-shortener/internal/config"
	"gitgub.com/rikiisworking/url-shortener/internal/storage"
	"github.com/gofiber/fiber/v3"
)

func ShortenRateLimit(redis *storage.RedisRepo, cfg config.Config) fiber.Handler {
	window := time.Duration(cfg.RateLimitWindowSecs) * time.Second

	return func(c fiber.Ctx) error {
		key := fmt.Sprintf("ratelimit:shorten:%s", c.IP())

		count, err := redis.IncrementRateLimit(c.Context(), key, window)
		if err != nil {
			return c.Next()
		}

		if count > int64(cfg.RateLimitMax) {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Rate limit exceeded. Try again later.",
			})
		}

		return c.Next()
	}
}
