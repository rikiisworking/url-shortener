package service

import (
	"context"
	"time"
)

// RateCounter is the storage dependency the rate limiter needs: an atomic
// counter that expires after a window. *storage.RedisRepo satisfies this.
type RateCounter interface {
	IncrementRate(ctx context.Context, key string, window time.Duration) (int64, error)
}

type RateLimitService struct {
	counter RateCounter
	limit   int
	window  time.Duration
}

func NewRateLimitService(counter RateCounter, limit int, window time.Duration) *RateLimitService {
	return &RateLimitService{
		counter: counter,
		limit:   limit,
		window:  window,
	}
}

// Allow records one request for identifier (e.g. a client IP) and reports
// whether it stays within the configured limit for the current window.
func (s *RateLimitService) Allow(ctx context.Context, identifier string) (bool, error) {
	count, err := s.counter.IncrementRate(ctx, "ratelimit:"+identifier, s.window)
	if err != nil {
		return false, err
	}
	return count <= int64(s.limit), nil
}
