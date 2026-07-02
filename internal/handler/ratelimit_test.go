package handler

import (
	"context"
	"testing"
	"time"

	"gitgub.com/rikiisworking/url-shortener/internal/config"
	"gitgub.com/rikiisworking/url-shortener/internal/service"
	"gitgub.com/rikiisworking/url-shortener/internal/storage"

	"github.com/gofiber/fiber/v3"
	"github.com/stretchr/testify/assert"
)

func TestRateLimitMiddleware(t *testing.T) {
	// Setup test Redis (assumes Redis is running for tests)
	cfg := config.Config{
		RedisAddr:    "localhost:6379",
		RateLimitRPM: 3, // Low limit for testing
	}
	
	redisRepo := storage.NewRedisRepo(cfg)
	
	// Clean up test key before and after
	testIP := "127.0.0.1"
	testKey := "ratelimit:" + testIP
	defer redisRepo.Client.Del(context.Background(), testKey)
	redisRepo.Client.Del(context.Background(), testKey)
	
	// Create handler with mock service (nil is ok for this test)
	handler := NewURLHandler(nil, redisRepo, cfg.RateLimitRPM)
	
	app := fiber.New()
	app.Post("/test", handler.RateLimitMiddleware(), func(c fiber.Ctx) error {
		return c.SendString("OK")
	})
	
	// Test: First 3 requests should succeed
	for i := 0; i < 3; i++ {
		req := fiber.AcquireRequest()
		req.Header.SetMethod("POST")
		req.SetRequestURI("/test")
		req.Header.Set("X-Forwarded-For", testIP)
		
		resp := fiber.AcquireResponse()
		err := app.Test(req, -1)
		
		assert.NoError(t, err)
		assert.Equal(t, fiber.StatusOK, resp.StatusCode(), "Request %d should succeed", i+1)
		
		fiber.ReleaseRequest(req)
		fiber.ReleaseResponse(resp)
	}
	
	// Test: 4th request should be rate limited
	req := fiber.AcquireRequest()
	req.Header.SetMethod("POST")
	req.SetRequestURI("/test")
	req.Header.Set("X-Forwarded-For", testIP)
	
	resp := fiber.AcquireResponse()
	err := app.Test(req, -1)
	
	assert.NoError(t, err)
	assert.Equal(t, fiber.StatusTooManyRequests, resp.StatusCode(), "4th request should be rate limited")
	
	fiber.ReleaseRequest(req)
	fiber.ReleaseResponse(resp)
	
	// Clean up
	redisRepo.Client.Del(context.Background(), testKey)
}
