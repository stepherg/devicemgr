package tr1d1um

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strings"
	"time"

	"github.com/stepherg/devicemgr/internal/backend"
	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/stepherg/devicemgr/internal/resilience"
)

// Client is a TR1D1UM service client for TR-181 operations
type Client struct {
	baseClient *backend.Client
	baseURL    string
	healthURL  string
	logger     *slog.Logger
	metrics    *observability.Metrics
}

// Parameter represents a TR-181 parameter with name, value, and data type
type Parameter struct {
	Name     string      `json:"name"`
	Value    interface{} `json:"value"`
	DataType int         `json:"dataType"`
}

// ParametersResponse represents the response from TR1D1UM parameter queries
type ParametersResponse struct {
	StatusCode int         `json:"statusCode"`
	Parameters []Parameter `json:"parameters"`
	Message    string      `json:"message,omitempty"`
}

// NewClient creates a new TR1D1UM client
func NewClient(baseURL, authToken string, logger *slog.Logger, metrics *observability.Metrics, options ...ClientOption) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("tr1d1um base URL is required")
	}

	// Default health URL is the same as base URL
	healthURL := baseURL

	// Create base HTTP client with circuit breaker and retry
	retryConfig := resilience.DefaultRetryConfig()

	clientConfig := &backend.ClientConfig{
		BaseURL:               baseURL,
		Timeout:               30 * time.Second,
		MaxFailures:           5,
		CircuitBreakerTimeout: 30 * time.Second,
		Retry:                 &retryConfig,
		ServiceName:           "tr1d1um",
		AuthToken:             authToken,
	}

	baseClient := backend.NewClient(clientConfig, metrics)

	client := &Client{
		baseClient: baseClient,
		baseURL:    baseURL,
		healthURL:  healthURL,
		logger:     logger,
		metrics:    metrics,
	}

	// Apply options
	for _, opt := range options {
		opt(client)
	}

	return client, nil
}

// ClientOption is a functional option for configuring the TR1D1UM client
type ClientOption func(*Client)

// WithHealthURL sets a custom health endpoint URL
func WithHealthURL(healthURL string) ClientOption {
	return func(c *Client) {
		c.healthURL = healthURL
	}
}

// GetDeviceParameters retrieves specific TR-181 parameters from a device
// Example: names = ["Device.DeviceInfo.ModelName", "Device.DeviceInfo.SoftwareVersion"]
func (c *Client) GetDeviceParameters(ctx context.Context, deviceID string, parameterNames []string) (*ParametersResponse, error) {
	if deviceID == "" {
		return nil, fmt.Errorf("device ID is required")
	}
	if len(parameterNames) == 0 {
		return nil, fmt.Errorf("at least one parameter name is required")
	}

	// Build request URL: GET /api/v2/device/{deviceId}/config?names=param1,param2
	namesQuery := url.QueryEscape(strings.Join(parameterNames, ","))
	path := fmt.Sprintf("/api/v2/device/%s/config?names=%s", deviceID, namesQuery)

	c.logger.DebugContext(ctx, "fetching device parameters from TR1D1UM",
		slog.String("device_id", deviceID),
		slog.Int("param_count", len(parameterNames)),
		slog.String("path", path))

	// Make request with circuit breaker
	resp, err := c.baseClient.Get(ctx, path)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch device parameters: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("device not found: %s", deviceID)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("tr1d1um returned status %d", resp.StatusCode)
	}

	var paramsResp ParametersResponse
	if err := json.NewDecoder(resp.Body).Decode(&paramsResp); err != nil {
		return nil, fmt.Errorf("failed to decode parameters response: %w", err)
	}

	c.logger.InfoContext(ctx, "device parameters retrieved from TR1D1UM",
		slog.String("device_id", deviceID),
		slog.Int("param_count", len(paramsResp.Parameters)),
		slog.Int("status_code", paramsResp.StatusCode))

	return &paramsResp, nil
}

// Health checks if TR1D1UM service is healthy
func (c *Client) Health(ctx context.Context) error {
	// Use healthURL if different from baseURL, otherwise use baseClient
	if c.healthURL != "" && c.healthURL != c.baseURL {
		// Make direct HTTP request to custom health endpoint
		req, err := http.NewRequestWithContext(ctx, "GET", fmt.Sprintf("%s/health", c.healthURL), nil)
		if err != nil {
			return fmt.Errorf("failed to create health check request: %w", err)
		}

		client := &http.Client{Timeout: 5 * time.Second}
		resp, err := client.Do(req)
		if err != nil {
			return fmt.Errorf("health check request failed: %w", err)
		}
		defer resp.Body.Close()

		if resp.StatusCode != http.StatusOK {
			return fmt.Errorf("tr1d1um health check failed with status %d", resp.StatusCode)
		}

		return nil
	}

	// Use baseClient for standard health check
	resp, err := c.baseClient.Get(ctx, "/health")
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("tr1d1um health check failed with status %d", resp.StatusCode)
	}

	return nil
}
