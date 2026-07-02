package service

import (
	"context"
	"testing"
	"time"
)

// fakeCounter is an in-memory RateCounter so the service logic can be tested
// without a real Redis.
type fakeCounter struct {
	counts map[string]int64
}

func (f *fakeCounter) IncrementRate(_ context.Context, key string, _ time.Duration) (int64, error) {
	if f.counts == nil {
		f.counts = map[string]int64{}
	}
	f.counts[key]++
	return f.counts[key], nil
}

func TestRateLimitServiceAllow(t *testing.T) {
	svc := NewRateLimitService(&fakeCounter{}, 10, time.Minute)
	ctx := context.Background()

	// First 10 requests from one IP are allowed.
	for i := 1; i <= 10; i++ {
		allowed, err := svc.Allow(ctx, "1.2.3.4")
		if err != nil {
			t.Fatalf("request %d: unexpected error: %v", i, err)
		}
		if !allowed {
			t.Fatalf("request %d should be allowed", i)
		}
	}

	// The 11th is blocked.
	allowed, err := svc.Allow(ctx, "1.2.3.4")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if allowed {
		t.Fatal("11th request should be blocked")
	}

	// A different IP has its own independent window.
	allowed, err = svc.Allow(ctx, "5.6.7.8")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !allowed {
		t.Fatal("first request from a different IP should be allowed")
	}
}
