package resilience

import (
	"context"
	"errors"
	"testing"
	"time"
)

func TestRetry_SuccessFirstAttempt(t *testing.T) {
	attempts := 0
	config := DefaultRetryConfig()

	err := Retry(context.Background(), config, func() error {
		attempts++
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if attempts != 1 {
		t.Errorf("expected 1 attempt, got %d", attempts)
	}
}

func TestRetry_SuccessAfterRetries(t *testing.T) {
	attempts := 0
	config := DefaultRetryConfig()
	testErr := errors.New("test error")

	err := Retry(context.Background(), config, func() error {
		attempts++
		if attempts < 3 {
			return testErr
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if attempts != 3 {
		t.Errorf("expected 3 attempts, got %d", attempts)
	}
}

func TestRetry_MaxAttemptsExceeded(t *testing.T) {
	attempts := 0
	config := RetryConfig{
		MaxAttempts:    2,
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     100 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
	}
	testErr := errors.New("test error")

	err := Retry(context.Background(), config, func() error {
		attempts++
		return testErr
	})

	if err != testErr {
		t.Errorf("expected test error, got %v", err)
	}
	// MaxAttempts 2 means initial + 2 retries = 3 total attempts
	if attempts != 3 {
		t.Errorf("expected 3 attempts (1 initial + 2 retries), got %d", attempts)
	}
}

func TestRetry_ContextCancellation(t *testing.T) {
	attempts := 0
	config := RetryConfig{
		MaxAttempts:    5,
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     1 * time.Second,
		Multiplier:     2.0,
		Jitter:         false,
	}
	testErr := errors.New("test error")

	ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
	defer cancel()

	err := Retry(ctx, config, func() error {
		attempts++
		return testErr
	})

	if err != context.DeadlineExceeded {
		t.Errorf("expected context.DeadlineExceeded, got %v", err)
	}
	if attempts > 2 {
		t.Errorf("expected at most 2 attempts before timeout, got %d", attempts)
	}
}

func TestRetry_ExponentialBackoff(t *testing.T) {
	config := RetryConfig{
		MaxAttempts:    3,
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     100 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
	}
	testErr := errors.New("test error")

	start := time.Now()
	Retry(context.Background(), config, func() error {
		return testErr
	})
	duration := time.Since(start)

	// Expected: 10ms + 20ms + 40ms = 70ms minimum
	if duration < 70*time.Millisecond {
		t.Errorf("expected at least 70ms with backoff, got %v", duration)
	}
}

func TestRetry_MaxBackoff(t *testing.T) {
	backoff := calculateBackoff(10, RetryConfig{
		InitialBackoff: 10 * time.Millisecond,
		MaxBackoff:     100 * time.Millisecond,
		Multiplier:     2.0,
		Jitter:         false,
	})

	if backoff > 100*time.Millisecond {
		t.Errorf("expected backoff to be capped at 100ms, got %v", backoff)
	}
}

func TestRetry_WithJitter(t *testing.T) {
	config := RetryConfig{
		InitialBackoff: 100 * time.Millisecond,
		MaxBackoff:     1 * time.Second,
		Multiplier:     2.0,
		Jitter:         true,
	}

	// Calculate backoff multiple times and verify they differ (jitter adds randomness)
	backoffs := make(map[time.Duration]bool)
	for i := 0; i < 10; i++ {
		backoff := calculateBackoff(1, config)
		backoffs[backoff] = true
	}

	// With jitter, we should see variation (at least 3 different values)
	if len(backoffs) < 3 {
		t.Errorf("expected variation with jitter, got only %d unique values", len(backoffs))
	}
}

func TestRetryWithBackoff_DefaultConfig(t *testing.T) {
	attempts := 0
	testErr := errors.New("test error")

	err := RetryWithBackoff(context.Background(), func() error {
		attempts++
		if attempts < 2 {
			return testErr
		}
		return nil
	})

	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if attempts != 2 {
		t.Errorf("expected 2 attempts, got %d", attempts)
	}
}
