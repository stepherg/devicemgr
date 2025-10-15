// Package backend provides HTTP client infrastructure for backend services
package backend

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/stepherg/devicemgr/internal/resilience"
)

// ClientConfig holds configuration for backend HTTP clients
type ClientConfig struct {
	// BaseURL is the base URL for the backend service
	BaseURL string

	// Timeout is the HTTP request timeout
	Timeout time.Duration

	// MaxFailures for circuit breaker (default: 5)
	MaxFailures uint32

	// CircuitBreakerTimeout is how long to wait before testing recovery (default: 30s)
	CircuitBreakerTimeout time.Duration

	// Retry configuration
	Retry *resilience.RetryConfig

	// ServiceName for metrics and logging
	ServiceName string

	// AuthToken is the Basic Auth token for backend authentication (optional)
	AuthToken string

	// AllowErrorResponses, when true, does not convert 5xx responses into errors in Do().
	// The raw http.Response will be returned to the caller so they can inspect status/body.
	// This is useful for upstreams where callers need error bodies for diagnostics.
	AllowErrorResponses bool
}

// Client provides resilient HTTP client for backend services
type Client struct {
	config         *ClientConfig
	httpClient     *http.Client
	circuitBreaker *resilience.CircuitBreaker
	metrics        *observability.Metrics
}

// NewClient creates a new backend client with circuit breaker and retry
func NewClient(config *ClientConfig, metrics *observability.Metrics) *Client {
	// Default configurations
	if config.Timeout == 0 {
		config.Timeout = 10 * time.Second
	}
	if config.MaxFailures == 0 {
		config.MaxFailures = 5
	}
	if config.CircuitBreakerTimeout == 0 {
		config.CircuitBreakerTimeout = 30 * time.Second
	}
	if config.Retry == nil {
		defaultRetry := resilience.DefaultRetryConfig()
		config.Retry = &defaultRetry
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		circuitBreaker: resilience.NewCircuitBreaker(
			config.ServiceName,
			config.MaxFailures,
			config.CircuitBreakerTimeout,
		),
		metrics: metrics,
	}
}

// Get performs a GET request with circuit breaker and retry
func (c *Client) Get(ctx context.Context, path string) (*http.Response, error) {
	return c.Do(ctx, http.MethodGet, path, nil)
}

// Post performs a POST request with circuit breaker and retry
func (c *Client) Post(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	return c.Do(ctx, http.MethodPost, path, body)
}

// Put performs a PUT request with circuit breaker and retry
func (c *Client) Put(ctx context.Context, path string, body interface{}) (*http.Response, error) {
	return c.Do(ctx, http.MethodPut, path, body)
}

// Delete performs a DELETE request with circuit breaker and retry
func (c *Client) Delete(ctx context.Context, path string) (*http.Response, error) {
	return c.Do(ctx, http.MethodDelete, path, nil)
}

// Do performs an HTTP request with circuit breaker and retry logic
func (c *Client) Do(ctx context.Context, method, path string, body interface{}) (*http.Response, error) {
	url := c.config.BaseURL + path

	// Wrap request in circuit breaker
	var resp *http.Response
	err := c.circuitBreaker.Call(func() error {
		// Wrap request in retry logic
		return resilience.Retry(ctx, *c.config.Retry, func() error {
			req, err := c.buildRequest(ctx, method, url, body)
			if err != nil {
				return err
			}

			// Execute request
			r, err := c.httpClient.Do(req)
			if err != nil {
				c.recordError(method, path, err)
				return err
			}

			// Check for server errors (5xx)
			if r.StatusCode >= 500 {
				c.recordError(method, path, fmt.Errorf("server error: %d", r.StatusCode))
				// Optionally allow returning the raw response so callers can read error body
				if c.config.AllowErrorResponses {
					// Record as a response (with 5xx) and return the response to caller
					c.recordSuccess(method, path, r.StatusCode)
					resp = r
					return nil
				}
				r.Body.Close()
				return fmt.Errorf("server error: %d", r.StatusCode)
			}

			// Success - record metrics
			c.recordSuccess(method, path, r.StatusCode)
			resp = r
			return nil
		})
	})

	if err != nil {
		return nil, err
	}

	return resp, nil
}

// buildRequest creates an HTTP request with proper headers
func (c *Client) buildRequest(ctx context.Context, method, url string, body interface{}) (*http.Request, error) {
	var bodyReader io.Reader

	if body != nil {
		jsonBody, err := json.Marshal(body)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal request body: %w", err)
		}
		bodyReader = bytes.NewReader(jsonBody)
	}

	req, err := http.NewRequestWithContext(ctx, method, url, bodyReader)
	if err != nil {
		return nil, err
	}

	// Add headers
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("User-Agent", "devicemgr/1.0")

	// Add Basic Auth if configured
	if c.config.AuthToken != "" {
		req.Header.Set("Authorization", "Basic "+c.config.AuthToken)
	}

	// Add request ID from context
	if requestID := observability.GetRequestID(ctx); requestID != "" {
		req.Header.Set("X-Request-ID", requestID)
	}

	return req, nil
}

// recordSuccess records successful request metrics
func (c *Client) recordSuccess(method, path string, statusCode int) {
	if c.metrics == nil {
		return
	}

	c.metrics.BackendRequestsTotal.WithLabelValues(
		c.config.ServiceName,
		method,
		fmt.Sprintf("%d", statusCode),
	).Inc()
}

// recordError records failed request metrics
func (c *Client) recordError(method, path string, err error) {
	if c.metrics == nil {
		return
	}

	c.metrics.BackendRequestsTotal.WithLabelValues(
		c.config.ServiceName,
		method,
		"error",
	).Inc()
}

// GetCircuitBreakerState returns current circuit breaker state for monitoring
func (c *Client) GetCircuitBreakerState() string {
	return c.circuitBreaker.State().String()
}
