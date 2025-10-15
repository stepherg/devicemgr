package backend

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/stepherg/devicemgr/internal/resilience"
)

func TestNewClient(t *testing.T) {
	config := &ClientConfig{
		BaseURL:     "http://localhost:8080",
		ServiceName: "test-service",
	}

	client := NewClient(config, nil)

	if client == nil {
		t.Error("Expected non-nil client")
	}
	if client.config.Timeout != 10*time.Second {
		t.Errorf("Expected default timeout 10s, got %v", client.config.Timeout)
	}
	if client.config.MaxFailures != 5 {
		t.Errorf("Expected default MaxFailures 5, got %d", client.config.MaxFailures)
	}
}

func TestClient_GetSuccess(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			t.Errorf("Expected GET, got %s", r.Method)
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
	}))
	defer server.Close()

	config := &ClientConfig{
		BaseURL:     server.URL,
		ServiceName: "test-service",
	}
	client := NewClient(config, nil)

	resp, err := client.Get(context.Background(), "/test")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		t.Errorf("Expected status 200, got %d", resp.StatusCode)
	}
}

func TestClient_PostSuccess(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("Expected POST, got %s", r.Method)
		}

		// Verify request body
		var body map[string]string
		json.NewDecoder(r.Body).Decode(&body)
		if body["key"] != "value" {
			t.Errorf("Expected key=value, got %v", body)
		}

		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(map[string]string{"created": "true"})
	}))
	defer server.Close()

	config := &ClientConfig{
		BaseURL:     server.URL,
		ServiceName: "test-service",
	}
	client := NewClient(config, nil)

	body := map[string]string{"key": "value"}
	resp, err := client.Post(context.Background(), "/test", body)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusCreated {
		t.Errorf("Expected status 201, got %d", resp.StatusCode)
	}
}

func TestClient_ServerError(t *testing.T) {
	// Mock server returns 500
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := &ClientConfig{
		BaseURL:     server.URL,
		ServiceName: "test-service",
		Retry: &resilience.RetryConfig{
			MaxAttempts:    1, // Only 1 retry to speed up test
			InitialBackoff: 10 * time.Millisecond,
			MaxBackoff:     100 * time.Millisecond,
			Multiplier:     2.0,
			Jitter:         false,
		},
	}
	client := NewClient(config, nil)

	_, err := client.Get(context.Background(), "/test")
	if err == nil {
		t.Error("Expected error for 500 response")
	}
}

func TestClient_CircuitBreakerOpens(t *testing.T) {
	requestCount := 0

	// Mock server that always fails
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requestCount++
		w.WriteHeader(http.StatusInternalServerError)
	}))
	defer server.Close()

	config := &ClientConfig{
		BaseURL:               server.URL,
		ServiceName:           "test-service",
		MaxFailures:           3,
		CircuitBreakerTimeout: 1 * time.Second,
		Retry: &resilience.RetryConfig{
			MaxAttempts:    0, // No retries for this test
			InitialBackoff: 10 * time.Millisecond,
			MaxBackoff:     100 * time.Millisecond,
			Multiplier:     2.0,
			Jitter:         false,
		},
	}
	client := NewClient(config, nil)

	// Make requests until circuit opens
	for i := 0; i < 5; i++ {
		client.Get(context.Background(), "/test")
	}

	// Circuit should be open now
	if client.circuitBreaker.State() != resilience.StateOpen {
		t.Errorf("Expected circuit breaker to be open, got %v", client.circuitBreaker.State())
	}

	// Subsequent request should fail fast without hitting server
	initialCount := requestCount
	_, err := client.Get(context.Background(), "/test")
	if err == nil {
		t.Error("Expected circuit breaker error")
	}

	// Server should not have received this request
	if requestCount > initialCount {
		t.Error("Circuit breaker should have prevented request")
	}
}

func TestClient_ContextCancellation(t *testing.T) {
	// Mock server with delay
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(100 * time.Millisecond)
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	config := &ClientConfig{
		BaseURL:     server.URL,
		ServiceName: "test-service",
		Timeout:     1 * time.Second, // Longer than delay
	}
	client := NewClient(config, nil)

	// Cancel context immediately
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
	defer cancel()

	_, err := client.Get(ctx, "/test")
	if err == nil {
		t.Error("Expected context cancellation error")
	}
}

func TestClient_GetCircuitBreakerState(t *testing.T) {
	config := &ClientConfig{
		BaseURL:     "http://localhost:8080",
		ServiceName: "test-service",
	}
	client := NewClient(config, nil)

	state := client.GetCircuitBreakerState()
	if state != "closed" {
		t.Errorf("Expected circuit breaker state 'closed', got %s", state)
	}
}

func TestClient_WithMetrics(t *testing.T) {
	// Mock server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))
	defer server.Close()

	metrics := observability.NewMetrics()
	config := &ClientConfig{
		BaseURL:     server.URL,
		ServiceName: "test-service",
	}
	client := NewClient(config, metrics)

	_, err := client.Get(context.Background(), "/test")
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// Metrics should have been recorded
	// (We can't easily verify Prometheus metrics in tests without more setup)
}
