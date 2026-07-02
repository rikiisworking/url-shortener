package handler

import (
	"time"

	"gitgub.com/rikiisworking/url-shortener/internal/service"
	"gitgub.com/rikiisworking/url-shortener/internal/storage"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v3"
)

type URLHandler struct {
	service      *service.URLService
	validator    *validator.Validate
	redisRepo    *storage.RedisRepo
	rateLimitRPM int
}

func NewURLHandler(svc *service.URLService, redisRepo *storage.RedisRepo, rateLimitRPM int) *URLHandler {
	return &URLHandler{
		service:      svc,
		validator:    validator.New(),
		redisRepo:    redisRepo,
		rateLimitRPM: rateLimitRPM,
	}
}

type ShortenRequest struct {
	URL string `json:"url" validate:"required,url"`
}

// RateLimitMiddleware limits requests per IP address
func (h *URLHandler) RateLimitMiddleware() fiber.Handler {
	return func(c fiber.Ctx) error {
		ip := c.IP()
		
		count, exceeded, err := h.redisRepo.CheckRateLimit(
			c.Context(),
			ip,
			h.rateLimitRPM,
			time.Minute,
		)
		
		if err != nil {
			// Log error but don't block request on Redis failure
			return c.Next()
		}
		
		// Set rate limit headers
		c.Set("X-RateLimit-Limit", string(rune(h.rateLimitRPM)))
		c.Set("X-RateLimit-Remaining", string(rune(max(0, int64(h.rateLimitRPM)-count))))
		
		if exceeded {
			return c.Status(fiber.StatusTooManyRequests).JSON(fiber.Map{
				"error": "Rate limit exceeded. Please try again later.",
			})
		}
		
		return c.Next()
	}
}

func max(a, b int64) int64 {
	if a > b {
		return a
	}
	return b
}

func (h *URLHandler) Shorten(c fiber.Ctx) error {
	var req ShortenRequest
	if err := c.Bind().JSON(&req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": "Invalid JSON"})
	}

	if err := h.validator.Struct(req); err != nil {
		return c.Status(fiber.StatusBadRequest).JSON(fiber.Map{"error": err.Error()})
	}

	shortCode, err := h.service.Shorten(c.Context(), req.URL)
	if err != nil {
		return c.Status(fiber.StatusInternalServerError).JSON(fiber.Map{"error": err.Error()})
	}

	shortURLHost := "http://" + c.Hostname()
	port, ok := c.Locals("port").(string)
	if ok && port != "80" {
		shortURLHost += ":" + port
	}

	shortURL := shortURLHost + "/" + shortCode

	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"short_code":   shortCode,
		"short_url":    shortURL,
		"original_url": req.URL,
	})
}

func (h *URLHandler) Redirect(c fiber.Ctx) error {
	shortCode := c.Params("shortCode")
	if shortCode == "" {
		return c.Status(fiber.StatusBadRequest).SendString("Short code required")
	}

	originalURL, err := h.service.GetOriginalURL(c.Context(), shortCode)
	if err != nil {
		return c.Status(fiber.StatusNotFound).SendString("URL not found")
	}

	return c.Redirect().To(originalURL)
}
