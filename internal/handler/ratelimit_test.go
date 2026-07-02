package handler

import (
	"context"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v3"
	"gitgub.com/rikiisworking/url-shortener/internal/config"
	"gitgub.com/rikiisworking/url-shortener/internal/storage"
)

func TestRateLimitMiddleware(t *testing.T) {
	// Setup miniredis for testing
	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("Failed to start miniredis: %v", err)
	}
	defer mr.Close()
	
	cfg := config.Config{
		RedisAddr:    mr.Addr(),
		RateLimitRPM: 3, // Low limit for testing
	}
	
	redisRepo := storage.NewRedisRepo(cfg)
	
	testIP := "127.0.0.1"
	
	// Create handler with mock service (nil is ok for this test)
	handler := NewURLHandler(nil, redisRepo, cfg.RateLimitRPM)
	
	app := fiber.New()
	app.Use(handler.RateLimitMiddleware())
	app.Get("/test", func(c fiber.Ctx) error {
		return c.SendString("OK")
	})
	
	// Test: First 3 requests should succeed
	for i := 0; i < 3; i++ {
		req := httptest.NewRequest("GET", "/test", nil)
		req.Header.Set("X-Forwarded-For", testIP)
		
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Request %d failed: %v", i+1, err)
		}
		
		if resp.StatusCode != fiber.StatusOK {
			t.Errorf("Request %d: expected status 200, got %d", i+1, resp.StatusCode)
		}
	}
	
	// Test: 4th request should be rate limited
	req := httptest.NewRequest("GET", "/test", nil)
	req.Header.Set("X-Forwarded-For", testIP)
	
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Rate limit test request failed: %v", err)
	}
	
	if resp.StatusCode != fiber.StatusTooManyRequests {
		t.Errorf("Expected status 429 (Too Many Requests), got %d", resp.StatusCode)
	}
}
