package resilience

import (
	"errors"
	"testing"
	"time"
)

func TestCircuitBreaker_InitialState(t *testing.T) {
	cb := NewCircuitBreaker("test", 3, 1*time.Second)

	if cb.State() != StateClosed {
		t.Errorf("expected initial state to be Closed, got %v", cb.State())
	}
	if cb.Failures() != 0 {
		t.Errorf("expected initial failures to be 0, got %d", cb.Failures())
	}
}

func TestCircuitBreaker_ClosedToOpen(t *testing.T) {
	cb := NewCircuitBreaker("test", 3, 1*time.Second)
	testErr := errors.New("test error")

	// First 2 failures should keep circuit closed
	for i := 0; i < 2; i++ {
		err := cb.Call(func() error { return testErr })
		if err != testErr {
			t.Errorf("expected test error, got %v", err)
		}
		if cb.State() != StateClosed {
			t.Errorf("expected state to be Closed after %d failures, got %v", i+1, cb.State())
		}
	}

	// 3rd failure should open circuit
	err := cb.Call(func() error { return testErr })
	if err != testErr {
		t.Errorf("expected test error, got %v", err)
	}
	if cb.State() != StateOpen {
		t.Errorf("expected state to be Open after 3 failures, got %v", cb.State())
	}
}

func TestCircuitBreaker_OpenRejectsRequests(t *testing.T) {
	cb := NewCircuitBreaker("test", 1, 1*time.Second)
	testErr := errors.New("test error")

	// Trigger open state
	cb.Call(func() error { return testErr })

	// Request should be rejected
	err := cb.Call(func() error { return nil })
	if err != ErrCircuitOpen {
		t.Errorf("expected ErrCircuitOpen, got %v", err)
	}
}

func TestCircuitBreaker_OpenToHalfOpen(t *testing.T) {
	cb := NewCircuitBreaker("test", 1, 100*time.Millisecond)
	testErr := errors.New("test error")

	// Trigger open state
	cb.Call(func() error { return testErr })

	// Wait for timeout
	time.Sleep(150 * time.Millisecond)

	// Next request should transition to half-open
	err := cb.Call(func() error { return nil })
	if err != nil {
		t.Errorf("expected no error in half-open, got %v", err)
	}
	if cb.State() != StateClosed {
		t.Errorf("expected state to be Closed after success in half-open, got %v", cb.State())
	}
}

func TestCircuitBreaker_HalfOpenToClosed(t *testing.T) {
	cb := NewCircuitBreaker("test", 1, 100*time.Millisecond)
	testErr := errors.New("test error")

	// Trigger open state
	cb.Call(func() error { return testErr })

	// Wait for timeout to transition to half-open
	time.Sleep(150 * time.Millisecond)

	// Success should close circuit
	err := cb.Call(func() error { return nil })
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if cb.State() != StateClosed {
		t.Errorf("expected state to be Closed, got %v", cb.State())
	}
	if cb.Failures() != 0 {
		t.Errorf("expected failures to be reset to 0, got %d", cb.Failures())
	}
}

func TestCircuitBreaker_HalfOpenToOpen(t *testing.T) {
	cb := NewCircuitBreaker("test", 1, 100*time.Millisecond)
	testErr := errors.New("test error")

	// Trigger open state
	cb.Call(func() error { return testErr })

	// Wait for timeout to transition to half-open
	time.Sleep(150 * time.Millisecond)

	// Failure should re-open circuit
	err := cb.Call(func() error { return testErr })
	if err != testErr {
		t.Errorf("expected test error, got %v", err)
	}
	if cb.State() != StateOpen {
		t.Errorf("expected state to be Open, got %v", cb.State())
	}
}

func TestCircuitBreaker_Reset(t *testing.T) {
	cb := NewCircuitBreaker("test", 1, 1*time.Second)
	testErr := errors.New("test error")

	// Trigger open state
	cb.Call(func() error { return testErr })

	// Reset should close circuit
	cb.Reset()
	if cb.State() != StateClosed {
		t.Errorf("expected state to be Closed after reset, got %v", cb.State())
	}
	if cb.Failures() != 0 {
		t.Errorf("expected failures to be 0 after reset, got %d", cb.Failures())
	}
}

func TestCircuitBreaker_ConcurrentCalls(t *testing.T) {
	cb := NewCircuitBreaker("test", 5, 1*time.Second)

	done := make(chan bool, 10)
	for i := 0; i < 10; i++ {
		go func() {
			cb.Call(func() error {
				time.Sleep(10 * time.Millisecond)
				return nil
			})
			done <- true
		}()
	}

	// Wait for all goroutines
	for i := 0; i < 10; i++ {
		<-done
	}

	if cb.State() != StateClosed {
		t.Errorf("expected state to be Closed, got %v", cb.State())
	}
}
