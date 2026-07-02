package handler

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"gitgub.com/rikiisworking/url-shortener/internal/config"
	"gitgub.com/rikiisworking/url-shortener/internal/storage"
	"github.com/alicebob/miniredis/v2"
	"github.com/gofiber/fiber/v3"
	"github.com/redis/go-redis/v9"
)

func setupRateLimitApp(t *testing.T, max int) *fiber.App {
	t.Helper()

	mr, err := miniredis.Run()
	if err != nil {
		t.Fatalf("failed to start miniredis: %v", err)
	}
	t.Cleanup(mr.Close)

	redisRepo := &storage.RedisRepo{
		Client: redis.NewClient(&redis.Options{Addr: mr.Addr()}),
	}

	cfg := config.Config{
		RateLimitMax:        max,
		RateLimitWindowSecs: 60,
	}

	app := fiber.New()
	app.Post("/api/shorten", ShortenRateLimit(redisRepo, cfg), func(c fiber.Ctx) error {
		return c.SendStatus(fiber.StatusCreated)
	})

	return app
}

func TestShortenRateLimit_allowsRequestsWithinLimit(t *testing.T) {
	app := setupRateLimitApp(t, 10)

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i+1, err)
		}
		if resp.StatusCode != fiber.StatusCreated {
			t.Fatalf("request %d: expected status %d, got %d", i+1, fiber.StatusCreated, resp.StatusCode)
		}
		resp.Body.Close()
	}
}

func TestShortenRateLimit_blocksRequestsOverLimit(t *testing.T) {
	app := setupRateLimitApp(t, 10)

	for i := 0; i < 10; i++ {
		req := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("request %d failed: %v", i+1, err)
		}
		resp.Body.Close()
	}

	req := httptest.NewRequest(http.MethodPost, "/api/shorten", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("11th request failed: %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != fiber.StatusTooManyRequests {
		t.Fatalf("expected status %d, got %d", fiber.StatusTooManyRequests, resp.StatusCode)
	}

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		t.Fatalf("failed to read response body: %v", err)
	}
	if len(body) == 0 {
		t.Fatal("expected error message in response body")
	}
}
