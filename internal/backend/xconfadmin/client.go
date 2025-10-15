package xconfadmin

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

// Client wraps the XConfAdmin API client with caching and circuit breaker
type Client struct {
	baseClient *backend.Client
	logger     *slog.Logger
	metrics    *observability.Metrics

	// Cache for configuration data (with TTL)
	configCache map[string]*cachedConfig
	cacheMutex  sync.RWMutex
	cacheTTL    time.Duration

	// Cache for firmware data (with TTL)
	firmwareCache map[string]*cachedFirmware
	firmwareMutex sync.RWMutex
	firmwareTTL   time.Duration

	// No caching for lists initially (MAC/IP)
}

// cachedConfig holds configuration with expiration time
type cachedConfig struct {
	config    *domain.Configuration
	expiresAt time.Time
}

// cachedFirmware holds firmware list with expiration time
type cachedFirmware struct {
	firmware  []*domain.FirmwareVersion
	expiresAt time.Time
}

// NewClient creates a new XConfAdmin client with circuit breaker and caching
func NewClient(baseURL string, logger *slog.Logger, metrics *observability.Metrics) (*Client, error) {
	if baseURL == "" {
		return nil, fmt.Errorf("baseURL cannot be empty")
	}

	// Create base HTTP client with circuit breaker and retry
	retryConfig := resilience.DefaultRetryConfig()

	clientConfig := &backend.ClientConfig{
		BaseURL:               baseURL,
		Timeout:               30 * time.Second,
		MaxFailures:           5,
		CircuitBreakerTimeout: 30 * time.Second,
		Retry:                 &retryConfig,
		ServiceName:           "xconfadmin",
		// Allow returning 5xx responses to callers for richer error context
		AllowErrorResponses: true,
	}

	baseClient := backend.NewClient(clientConfig, metrics)

	return &Client{
		baseClient:    baseClient,
		logger:        logger,
		metrics:       metrics,
		configCache:   make(map[string]*cachedConfig),
		cacheTTL:      10 * time.Second, // Config caching for 10 seconds
		firmwareCache: make(map[string]*cachedFirmware),
		firmwareTTL:   60 * time.Second, // Firmware caching for 60 seconds
	}, nil
}

// GetConfig retrieves device configuration from XConfAdmin with caching
func (c *Client) GetConfig(ctx context.Context, deviceID string) (*domain.Configuration, error) {
	// Check cache first
	c.cacheMutex.RLock()
	if cached, exists := c.configCache[deviceID]; exists {
		if time.Now().Before(cached.expiresAt) {
			c.cacheMutex.RUnlock()
			c.logger.Debug("config cache hit", "deviceID", deviceID)
			return cached.config, nil
		}
	}
	c.cacheMutex.RUnlock()

	c.logger.Debug("config cache miss", "deviceID", deviceID)

	// Build request URL
	url := fmt.Sprintf("/api/v1/config/%s", deviceID)

	// Make request with circuit breaker
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to get config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("device not found: %s", deviceID)
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var configResp ConfigResponse
	if err := json.NewDecoder(resp.Body).Decode(&configResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to domain type
	config := &domain.Configuration{
		DeviceID:   configResp.DeviceID,
		Version:    configResp.Version,
		Parameters: configResp.Parameters,
		Source:     domain.ConfigSourceXConfAdmin,
		UpdatedAt:  time.Unix(configResp.UpdatedAt, 0),
	}

	// Update cache
	c.cacheMutex.Lock()
	c.configCache[deviceID] = &cachedConfig{
		config:    config,
		expiresAt: time.Now().Add(c.cacheTTL),
	}
	c.cacheMutex.Unlock()

	return config, nil
}

// PutConfig updates device configuration in XConfAdmin with optimistic locking
func (c *Client) PutConfig(ctx context.Context, deviceID string, config *domain.Configuration) error {
	if config == nil {
		return fmt.Errorf("config cannot be nil")
	}

	updateReq := ConfigUpdateRequest{
		DeviceID:   deviceID,
		Version:    config.Version,
		Parameters: config.Parameters,
	}

	// Build request URL
	url := fmt.Sprintf("/api/v1/config/%s", deviceID)

	// Make request with circuit breaker
	resp, err := c.baseClient.Put(ctx, url, updateReq)
	if err != nil {
		return fmt.Errorf("failed to update config: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return fmt.Errorf("device not found: %s", deviceID)
	}

	if resp.StatusCode == http.StatusConflict {
		return fmt.Errorf("version conflict: configuration was modified by another request")
	}

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var updateResp ConfigUpdateResponse
	if err := json.NewDecoder(resp.Body).Decode(&updateResp); err != nil {
		return fmt.Errorf("failed to decode response: %w", err)
	}

	if !updateResp.Success {
		return fmt.Errorf("config update failed: %s", updateResp.Message)
	}

	// Invalidate cache for this device
	c.cacheMutex.Lock()
	delete(c.configCache, deviceID)
	c.cacheMutex.Unlock()

	c.logger.Info("configuration updated", "deviceID", deviceID, "newVersion", updateResp.Version)

	return nil
}

// ListFirmware retrieves available firmware versions from XConfAdmin with caching
func (c *Client) ListFirmware(ctx context.Context, model string) ([]*domain.FirmwareVersion, error) {
	// Create cache key (empty string for all models, or specific model)
	cacheKey := model
	if cacheKey == "" {
		cacheKey = "_all_"
	}

	// Check cache first
	c.firmwareMutex.RLock()
	if cached, exists := c.firmwareCache[cacheKey]; exists {
		if time.Now().Before(cached.expiresAt) {
			c.firmwareMutex.RUnlock()
			c.logger.Debug("firmware cache hit", "model", model)
			return cached.firmware, nil
		}
	}
	c.firmwareMutex.RUnlock()

	c.logger.Debug("firmware cache miss", "model", model)

	// Build request URL
	url := "/api/v1/firmware"
	if model != "" {
		url = fmt.Sprintf("%s?model=%s", url, model)
	}

	// Make request with circuit breaker
	resp, err := c.baseClient.Get(ctx, url)
	if err != nil {
		return nil, fmt.Errorf("failed to list firmware: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var firmwareResp []FirmwareResponse
	if err := json.NewDecoder(resp.Body).Decode(&firmwareResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	// Convert to domain types
	firmware := make([]*domain.FirmwareVersion, 0, len(firmwareResp))
	for _, fw := range firmwareResp {
		firmware = append(firmware, &domain.FirmwareVersion{
			Version:      fw.Version,
			Model:        fw.Model,
			DownloadURL:  fw.DownloadURL,
			Checksum:     fw.Checksum,
			Size:         fw.Size,
			ReleaseNotes: fw.ReleaseNotes,
		})
	}

	// Update cache
	c.firmwareMutex.Lock()
	c.firmwareCache[cacheKey] = &cachedFirmware{
		firmware:  firmware,
		expiresAt: time.Now().Add(c.firmwareTTL),
	}
	c.firmwareMutex.Unlock()

	return firmware, nil
}

// Health checks the health of the XConfAdmin backend
func (c *Client) Health(ctx context.Context) error {
	resp, err := c.baseClient.Get(ctx, "/health")
	if err != nil {
		return fmt.Errorf("xconfadmin health check failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("xconfadmin unhealthy: status %d", resp.StatusCode)
	}

	return nil
}
