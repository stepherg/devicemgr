package middleware

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"github.com/redis/go-redis/v9"
)

// RateLimiter implements Redis-based rate limiting per API key
type RateLimiter struct {
	redis          *redis.Client
	requestsPerMin int
	mu             sync.RWMutex
}

// NewRateLimiter creates a new rate limiter
func NewRateLimiter(redisClient *redis.Client, requestsPerMin int) *RateLimiter {
	return &RateLimiter{
		redis:          redisClient,
		requestsPerMin: requestsPerMin,
	}
}

// RateLimit middleware enforces rate limiting per API key
func RateLimit(limiter *RateLimiter) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Get API key from context (set by auth middleware)
			apiKey := GetAPIKey(r.Context())
			if apiKey == nil {
				// No API key in context, skip rate limiting
				// (health endpoints don't have API keys)
				next.ServeHTTP(w, r)
				return
			}

			// Check rate limit
			allowed, retryAfter, err := limiter.checkRateLimit(r.Context(), apiKey.Key)
			if err != nil {
				// On error, allow request but log error
				fmt.Printf("Rate limit check error: %v\n", err)
				next.ServeHTTP(w, r)
				return
			}

			if !allowed {
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("Retry-After", fmt.Sprintf("%d", retryAfter))
				w.WriteHeader(http.StatusTooManyRequests)
				w.Write([]byte(`{"error":"Rate limit exceeded"}`))
				return
			}

			next.ServeHTTP(w, r)
		})
	}
}

// checkRateLimit checks if request is within rate limit
func (rl *RateLimiter) checkRateLimit(ctx context.Context, apiKey string) (bool, int, error) {
	now := time.Now()
	windowKey := fmt.Sprintf("ratelimit:%s:%d", apiKey, now.Unix()/60) // 1-minute window

	// Increment counter
	count, err := rl.redis.Incr(ctx, windowKey).Result()
	if err != nil {
		return false, 0, err
	}

	// Set expiration on first request in window
	if count == 1 {
		rl.redis.Expire(ctx, windowKey, 2*time.Minute)
	}

	// Check if over limit
	if count > int64(rl.requestsPerMin) {
		// Calculate retry after
		windowEnd := ((now.Unix() / 60) + 1) * 60
		retryAfter := int(windowEnd - now.Unix())
		return false, retryAfter, nil
	}

	return true, 0, nil
}
