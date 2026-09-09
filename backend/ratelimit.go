package main

import (
	"sync"
	"time"
)

// rateLimiter is a small in-memory limiter for /api/ask: every question there
// costs money, so one visitor can't sit on the button all afternoon.
//
// In memory means it resets on deploy and doesn't add up across instances,
// which is fine - Shelf runs as a single container on Render's free tier.
type rateLimiter struct {
	mu     sync.Mutex
	hits   map[string][]time.Time
	limit  int
	window time.Duration
}

func newRateLimiter(limit int, window time.Duration) *rateLimiter {
	return &rateLimiter{hits: map[string][]time.Time{}, limit: limit, window: window}
}

// allow records an attempt and reports whether it fits inside the window.
func (r *rateLimiter) allow(key string) bool {
	r.mu.Lock()
	defer r.mu.Unlock()

	cutoff := time.Now().Add(-r.window)

	// forget everyone whose attempts have all aged out, so the map can't grow
	// forever on a public endpoint
	for k, times := range r.hits {
		kept := times[:0]
		for _, t := range times {
			if t.After(cutoff) {
				kept = append(kept, t)
			}
		}
		if len(kept) == 0 {
			delete(r.hits, k)
			continue
		}
		r.hits[k] = kept
	}

	if len(r.hits[key]) >= r.limit {
		return false
	}
	r.hits[key] = append(r.hits[key], time.Now())
	return true
}
