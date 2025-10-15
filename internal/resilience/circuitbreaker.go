// Package resilience provides resilience patterns for backend service communication
package resilience

import (
	"errors"
	"sync"
	"time"
)

// CircuitBreaker implements the circuit breaker pattern with 3 states
type CircuitBreaker struct {
	name          string
	maxFailures   uint32
	timeout       time.Duration
	state         CircuitState
	failures      uint32
	lastFailTime  time.Time
	lastStateTime time.Time
	mu            sync.RWMutex
}

// CircuitState represents the state of the circuit breaker
type CircuitState int

const (
	// StateClosed means circuit is closed, requests pass through
	StateClosed CircuitState = iota
	// StateOpen means circuit is open, requests fail immediately
	StateOpen
	// StateHalfOpen means circuit is testing if backend recovered
	StateHalfOpen
)

// String returns string representation of circuit state
func (s CircuitState) String() string {
	switch s {
	case StateClosed:
		return "closed"
	case StateOpen:
		return "open"
	case StateHalfOpen:
		return "half-open"
	default:
		return "unknown"
	}
}

var (
	// ErrCircuitOpen is returned when circuit breaker is open
	ErrCircuitOpen = errors.New("circuit breaker is open")
	// ErrTooManyRequests is returned when too many requests in half-open state
	ErrTooManyRequests = errors.New("too many requests")
)

// NewCircuitBreaker creates a new circuit breaker
// maxFailures: number of failures before opening circuit
// timeout: duration to wait before transitioning from open to half-open
func NewCircuitBreaker(name string, maxFailures uint32, timeout time.Duration) *CircuitBreaker {
	return &CircuitBreaker{
		name:          name,
		maxFailures:   maxFailures,
		timeout:       timeout,
		state:         StateClosed,
		lastStateTime: time.Now(),
	}
}

// Call executes the given function if circuit allows it
func (cb *CircuitBreaker) Call(fn func() error) error {
	if err := cb.beforeRequest(); err != nil {
		return err
	}

	err := fn()

	cb.afterRequest(err)
	return err
}

// beforeRequest checks if request should be allowed
func (cb *CircuitBreaker) beforeRequest() error {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	switch cb.state {
	case StateClosed:
		return nil
	case StateOpen:
		// Check if timeout elapsed to transition to half-open
		if time.Since(cb.lastStateTime) > cb.timeout {
			cb.setState(StateHalfOpen)
			return nil
		}
		return ErrCircuitOpen
	case StateHalfOpen:
		// Allow one request in half-open state
		return nil
	default:
		return ErrCircuitOpen
	}
}

// afterRequest updates circuit breaker state based on request result
func (cb *CircuitBreaker) afterRequest(err error) {
	cb.mu.Lock()
	defer cb.mu.Unlock()

	if err != nil {
		cb.onFailure()
	} else {
		cb.onSuccess()
	}
}

// onSuccess handles successful request
func (cb *CircuitBreaker) onSuccess() {
	switch cb.state {
	case StateClosed:
		cb.failures = 0
	case StateHalfOpen:
		// Success in half-open state closes the circuit
		cb.setState(StateClosed)
		cb.failures = 0
	}
}

// onFailure handles failed request
func (cb *CircuitBreaker) onFailure() {
	cb.failures++
	cb.lastFailTime = time.Now()

	switch cb.state {
	case StateClosed:
		if cb.failures >= cb.maxFailures {
			cb.setState(StateOpen)
		}
	case StateHalfOpen:
		// Failure in half-open state opens the circuit again
		cb.setState(StateOpen)
	}
}

// setState transitions to new state
func (cb *CircuitBreaker) setState(state CircuitState) {
	if cb.state == state {
		return
	}

	cb.state = state
	cb.lastStateTime = time.Now()
}

// State returns current circuit state
func (cb *CircuitBreaker) State() CircuitState {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.state
}

// Name returns circuit breaker name
func (cb *CircuitBreaker) Name() string {
	return cb.name
}

// Failures returns current failure count
func (cb *CircuitBreaker) Failures() uint32 {
	cb.mu.RLock()
	defer cb.mu.RUnlock()
	return cb.failures
}

// Reset resets the circuit breaker to closed state
func (cb *CircuitBreaker) Reset() {
	cb.mu.Lock()
	defer cb.mu.Unlock()
	cb.setState(StateClosed)
	cb.failures = 0
}
