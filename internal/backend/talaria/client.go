package talaria

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"sync"
	"time"

	"github.com/stepherg/devicemgr/internal/backend"
	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/stepherg/devicemgr/internal/resilience"
)

const (
	// StatsCacheTTL is how long to cache device statistics (5 seconds)
	StatsCacheTTL = 5 * time.Second
)

// Client is a Talaria service client with caching
type Client struct {
	baseClient      *backend.Client
	baseURL         string
	healthURL       string
	logger          *slog.Logger
	metrics         *observability.Metrics
	statsCache      map[string]*cachedStats
	statsCacheMutex sync.RWMutex
}

// cachedStats holds cached device statistics with expiration
type cachedStats struct {
	stats     *domain.DeviceStatus
	expiresAt time.Time
}

// NewClient creates a new Talaria client
func NewClient(baseURL, authToken string, logger *slog.Logger, metrics *observability.Metrics, options ...ClientOption) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("talaria base URL is required")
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
		ServiceName:           "talaria",
		AuthToken:             authToken,
	}

	baseClient := backend.NewClient(clientConfig, metrics)

	client := &Client{
		baseClient: baseClient,
		baseURL:    baseURL,
		healthURL:  healthURL,
		logger:     logger,
		metrics:    metrics,
		statsCache: make(map[string]*cachedStats),
	}

	// Apply options
	for _, opt := range options {
		opt(client)
	}

	return client, nil
}

// ClientOption is a functional option for configuring the Talaria client
type ClientOption func(*Client)

// WithHealthURL sets a custom health endpoint URL
func WithHealthURL(healthURL string) ClientOption {
	return func(c *Client) {
		c.healthURL = healthURL
	}
}

// GetDeviceStats retrieves device statistics from Talaria with 5-second caching
func (c *Client) GetDeviceStats(ctx context.Context, deviceID string) (*domain.DeviceStatus, error) {
	// Check cache first
	c.statsCacheMutex.RLock()
	if cached, found := c.statsCache[deviceID]; found {
		if time.Now().Before(cached.expiresAt) {
			c.statsCacheMutex.RUnlock()
			c.logger.Debug("device stats cache hit",
				slog.String("device_id", deviceID),
				slog.Time("expires_at", cached.expiresAt))
			return cached.stats, nil
		}
	}
	c.statsCacheMutex.RUnlock()

	// Cache miss or expired - fetch from Talaria
	c.logger.Debug("device stats cache miss, fetching from Talaria",
		slog.String("device_id", deviceID))

	// Build request URL: GET /api/v2/device/{deviceId}/stat
	url := fmt.Sprintf("/api/v2/device/%s/stat", deviceID)

	// Make request with circuit breaker
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch device stats: %w", err)
	}
	defer resp.Body.Close()

	// Check response status
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("talaria returned status %d", resp.StatusCode)
	}

	// Decode response
	var talariaResp DeviceStatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&talariaResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Parse uptime duration string (e.g., "2h12m54.41162458s")
	uptimeSeconds := int64(0)
	if talariaResp.Statistics.UpTime != "" {
		if duration, err := time.ParseDuration(talariaResp.Statistics.UpTime); err == nil {
			uptimeSeconds = int64(duration.Seconds())
		}
	}

	// Determine connection state based on presence in stats
	connectionState := domain.ConnectionStateOnline
	if uptimeSeconds == 0 {
		connectionState = domain.ConnectionStateUnknown
	}

	// Convert to domain type
	stats := &domain.DeviceStatus{
		DeviceID:         talariaResp.DeviceID,
		ConnectionState:  connectionState,
		Uptime:           uptimeSeconds,
		BytesSent:        talariaResp.Statistics.BytesSent,
		BytesReceived:    talariaResp.Statistics.BytesReceived,
		MessagesSent:     talariaResp.Statistics.MessagesSent,
		MessagesReceived: talariaResp.Statistics.MessagesReceived,
		LastPingTime:     talariaResp.Statistics.ConnectedAt, // Use ConnectedAt as last activity
		RetrievedAt:      time.Now().UTC(),
	}

	// Update cache
	c.statsCacheMutex.Lock()
	c.statsCache[deviceID] = &cachedStats{
		stats:     stats,
		expiresAt: time.Now().Add(StatsCacheTTL),
	}
	c.statsCacheMutex.Unlock()

	c.logger.Info("device stats retrieved from Talaria",
		slog.String("device_id", deviceID),
		slog.Int64("uptime_seconds", stats.Uptime))

	return stats, nil
}

// ListDevices retrieves all connected devices from Talaria
func (c *Client) ListDevices(ctx context.Context) ([]DeviceListItem, error) {
	// Build request URL: GET /api/v2/devices
	url := "/api/v2/devices"

	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch device list: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("talaria returned status %d", resp.StatusCode)
	}

	var deviceList DeviceListResponse
	if err := json.NewDecoder(resp.Body).Decode(&deviceList); err != nil {
		return nil, fmt.Errorf("failed to decode device list response: %w", err)
	}

	c.logger.Info("device list retrieved from Talaria",
		slog.Int("device_count", len(deviceList.Devices)))

	return deviceList.Devices, nil
}

// GetDevice retrieves device information from Talaria
// Note: Talaria doesn't have a single device endpoint, so we use the list endpoint
// and filter for the specific device
func (c *Client) GetDevice(ctx context.Context, deviceID string) (*domain.Device, error) {
	c.logger.Debug("fetching device from Talaria",
		slog.String("device_id", deviceID))

	// Get all devices from Talaria
	devices, err := c.ListDevices(ctx)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch device list: %w", err)
	}

	c.logger.Debug("searching for device in list",
		slog.String("looking_for", deviceID),
		slog.Int("total_devices", len(devices)))

	// Find the specific device
	for _, d := range devices {
		if d.ID == deviceID {
			// Found the device - convert to domain type
			device := &domain.Device{
				ID:              d.ID,
				ConnectionState: domain.ConnectionStateOnline, // Device in list means it's connected
				LastSeen:        d.Statistics.ConnectedAt,
			}

			c.logger.Info("device info retrieved from Talaria",
				slog.String("device_id", deviceID),
				slog.String("connection_state", string(device.ConnectionState)))

			return device, nil
		}
	}

	// Device not found in list
	c.logger.Debug("device not found in Talaria device list",
		slog.String("device_id", deviceID))
	return nil, fmt.Errorf("device not found: %s", deviceID)
}

// Health checks if Talaria service is healthy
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
			return fmt.Errorf("talaria health check failed with status %d", resp.StatusCode)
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
		return fmt.Errorf("talaria health check failed with status %d", resp.StatusCode)
	}

	return nil
}

// convertConnectionState converts Talaria connection state to domain ConnectionState
func convertConnectionState(state string) domain.ConnectionState {
	switch state {
	case "online", "connected":
		return domain.ConnectionStateOnline
	case "offline", "disconnected":
		return domain.ConnectionStateOffline
	default:
		return domain.ConnectionStateUnknown
	}
}

// ClearCache clears the statistics cache (useful for testing)
func (c *Client) ClearCache() {
	c.statsCacheMutex.Lock()
	defer c.statsCacheMutex.Unlock()
	c.statsCache = make(map[string]*cachedStats)
}
