package middleware

import (
	"gitgub.com/rikiisworking/url-shortener/internal/service"

	"github.com/gofiber/fiber/v3"
)

// RateLimit returns a Fiber middleware that limits requests per client IP using
// the given RateLimitService. The counting/window logic lives in the service;
// this layer only maps the decision to an HTTP response.
func RateLimit(svc *service.RateLimitService) fiber.Handler {
	return func(c fiber.Ctx) error {
		allowed, err := svc.Allow(c.Context(), c.IP())
		if err != nil {
			// Fail open: a Redis outage should not take down the endpoint.
			return c.Next()
		}
		if !allowed {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "rate limit exceeded, try again later",
			})
		}
		return c.Next()
	}
}
