package resilience

import (
	"context"
	"errors"
	"math"
	"math/rand"
	"time"
)

// RetryConfig configures retry behavior
type RetryConfig struct {
	// MaxAttempts is maximum number of retry attempts (0 means no retries)
	MaxAttempts int
	// InitialBackoff is the initial backoff duration
	InitialBackoff time.Duration
	// MaxBackoff is the maximum backoff duration
	MaxBackoff time.Duration
	// Multiplier is the backoff multiplier (typically 2 for exponential)
	Multiplier float64
	// Jitter adds randomness to backoff to prevent thundering herd
	Jitter bool
	// RetryableErrors are errors that should trigger retry
	RetryableErrors []error
}

// DefaultRetryConfig returns default retry configuration
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxAttempts:    3,
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     5 * time.Second,
		Multiplier:     2.0,
		Jitter:         true,
	}
}

var (
	// ErrMaxAttemptsExceeded is returned when max retry attempts exceeded
	ErrMaxAttemptsExceeded = errors.New("max retry attempts exceeded")
)

// Retry executes the given function with exponential backoff retry
func Retry(ctx context.Context, config RetryConfig, fn func() error) error {
	var lastErr error

	for attempt := 0; attempt <= config.MaxAttempts; attempt++ {
		// First attempt is not a retry
		if attempt > 0 {
			backoff := calculateBackoff(attempt-1, config)

			select {
			case <-time.After(backoff):
				// Continue to retry
			case <-ctx.Done():
				return ctx.Err()
			}
		}

		lastErr = fn()
		if lastErr == nil {
			return nil
		}

		// Check if error is retryable
		if !isRetryable(lastErr, config.RetryableErrors) {
			return lastErr
		}

		// Check if we should continue retrying
		if attempt >= config.MaxAttempts {
			break
		}
	}

	return lastErr
}

// calculateBackoff calculates backoff duration for given attempt
func calculateBackoff(attempt int, config RetryConfig) time.Duration {
	backoff := float64(config.InitialBackoff) * math.Pow(config.Multiplier, float64(attempt))

	if backoff > float64(config.MaxBackoff) {
		backoff = float64(config.MaxBackoff)
	}

	if config.Jitter {
		// Add jitter: random value between 0 and backoff
		jitter := rand.Float64() * backoff
		backoff = backoff/2 + jitter/2
	}

	return time.Duration(backoff)
}

// isRetryable checks if error should trigger retry
func isRetryable(err error, retryableErrors []error) bool {
	if len(retryableErrors) == 0 {
		// If no specific errors defined, retry all errors
		return true
	}

	for _, retryableErr := range retryableErrors {
		if errors.Is(err, retryableErr) {
			return true
		}
	}

	return false
}

// RetryWithBackoff is a convenience function that uses default config
func RetryWithBackoff(ctx context.Context, fn func() error) error {
	return Retry(ctx, DefaultRetryConfig(), fn)
}
