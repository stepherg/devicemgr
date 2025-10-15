package argus

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
) // CaduceusWebhook represents the Caduceus webhook format stored in Argus
type CaduceusWebhook struct {
	PartnerIDs []string      `json:"PartnerIDs"`
	Webhook    WebhookConfig `json:"Webhook"`
}

// WebhookConfig contains the webhook configuration in Caduceus format
type WebhookConfig struct {
	Config                HTTPConfig `json:"config"`
	Duration              int64      `json:"duration"`
	Events                []string   `json:"events"`
	FailureURL            string     `json:"failure_url"`
	Matcher               Matcher    `json:"matcher"`
	RegisteredFromAddress string     `json:"registered_from_address"`
	Until                 time.Time  `json:"until"`
}

// HTTPConfig contains HTTP-specific webhook settings
type HTTPConfig struct {
	ContentType string `json:"content_type"`
	URL         string `json:"url"`
}

// Matcher contains device matching criteria
type Matcher struct {
	DeviceID []string `json:"device_id"`
}

// Client implements the WebhookClient interface using Argus as the backend
type Client struct {
	baseURL    string
	healthURL  string
	bucket     string
	httpClient *http.Client
	logger     *slog.Logger
	owner      string
	authToken  string
}

// ArgusItem represents an item stored in Argus
type ArgusItem struct {
	ID   string                 `json:"id"`
	Data map[string]interface{} `json:"data"`
	TTL  *int64                 `json:"ttl,omitempty"`
}

// NewClient creates a new Argus client
func NewClient(baseURL string, logger *slog.Logger, options ...ClientOption) *Client {
	healthURL := baseURL
	if baseURL == "http://localhost:6600" {
		healthURL = "http://localhost:6602"
	}

	client := &Client{
		baseURL:    baseURL,
		healthURL:  healthURL,
		bucket:     "webhooks",
		httpClient: &http.Client{Timeout: 30 * time.Second},
		logger:     logger,
		owner:      "devicemgr",
		authToken:  "dXNlcjpwYXNz",
	}

	for _, opt := range options {
		opt(client)
	}

	return client
}

// ClientOption is a functional option for configuring the Argus client
type ClientOption func(*Client)

// WithBucket sets the Argus bucket name
func WithBucket(bucket string) ClientOption {
	return func(c *Client) {
		c.bucket = bucket
	}
}

// WithTimeout sets the HTTP client timeout
func WithTimeout(timeout time.Duration) ClientOption {
	return func(c *Client) {
		c.httpClient.Timeout = timeout
	}
}

// WithOwner sets the X-Xmidt-Owner header value
func WithOwner(owner string) ClientOption {
	return func(c *Client) {
		c.owner = owner
	}
}

// WithAuthToken sets the Basic auth token
func WithAuthToken(token string) ClientOption {
	return func(c *Client) {
		c.authToken = token
	}
}

// WithHealthURL sets a custom health endpoint URL
func WithHealthURL(healthURL string) ClientOption {
	return func(c *Client) {
		c.healthURL = healthURL
	}
}

// webhookToArgusItem converts a domain.Webhook to an ArgusItem with Caduceus format
func (c *Client) webhookToArgusItem(webhook *domain.Webhook) (*ArgusItem, error) {
	duration := int64(3600000000000)

	until := time.Now().Add(1 * time.Hour)
	if !webhook.UpdatedAt.IsZero() {
		until = webhook.UpdatedAt.Add(1 * time.Hour)
	}

	events := make([]string, len(webhook.Events))
	for i, event := range webhook.Events {
		if strings.Contains(event, "*") || strings.Contains(event, ".*") {
			events[i] = event
		} else {
			events[i] = "^" + strings.ReplaceAll(event, ".", "\\.") + "$"
		}
	}

	if len(events) == 0 {
		events = []string{".*"}
	}

	deviceIDPatterns := []string{".*"}
	if len(webhook.Filters) > 0 {
		deviceIDPatterns = []string{}
		for key, value := range webhook.Filters {
			if key == "device_id" || key == "deviceId" {
				deviceIDPatterns = append(deviceIDPatterns, value)
			} else {
				deviceIDPatterns = append(deviceIDPatterns, fmt.Sprintf(".*%s.*", value))
			}
		}
	}

	caduceusWebhook := CaduceusWebhook{
		PartnerIDs: nil,
		Webhook: WebhookConfig{
			Config: HTTPConfig{
				ContentType: "application/json",
				URL:         webhook.URL,
			},
			Duration:              duration,
			Events:                events,
			FailureURL:            "",
			Matcher:               Matcher{DeviceID: deviceIDPatterns},
			RegisteredFromAddress: "devicemgr",
			Until:                 until,
		},
	}

	data, err := json.Marshal(caduceusWebhook)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal Caduceus webhook: %w", err)
	}

	var webhookData map[string]interface{}
	if err := json.Unmarshal(data, &webhookData); err != nil {
		return nil, fmt.Errorf("failed to unmarshal webhook data: %w", err)
	}

	ttl := int64(86400)

	item := &ArgusItem{
		ID:   webhook.ID,
		Data: webhookData,
		TTL:  &ttl,
	}

	return item, nil
}

// argusItemToWebhook converts an ArgusItem with Caduceus format to a domain.Webhook
func (c *Client) argusItemToWebhook(item *ArgusItem) (*domain.Webhook, error) {
	data, err := json.Marshal(item.Data)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal item data: %w", err)
	}

	var caduceusWebhook CaduceusWebhook
	if err := json.Unmarshal(data, &caduceusWebhook); err != nil {
		return nil, fmt.Errorf("failed to unmarshal Caduceus webhook: %w", err)
	}

	events := make([]string, 0, len(caduceusWebhook.Webhook.Events))
	for _, pattern := range caduceusWebhook.Webhook.Events {
		if pattern == ".*" {
			continue
		}
		event := strings.TrimPrefix(pattern, "^")
		event = strings.TrimSuffix(event, "$")
		event = strings.ReplaceAll(event, "\\.", ".")
		if event != "" && event != ".*" {
			events = append(events, event)
		}
	}

	filters := make(map[string]string)
	if len(caduceusWebhook.Webhook.Matcher.DeviceID) > 0 {
		for _, pattern := range caduceusWebhook.Webhook.Matcher.DeviceID {
			if pattern != ".*" {
				cleanPattern := strings.TrimPrefix(pattern, ".*")
				cleanPattern = strings.TrimSuffix(cleanPattern, ".*")
				if cleanPattern != "" {
					filters["device_id"] = cleanPattern
					break
				}
			}
		}
	}

	active := time.Now().Before(caduceusWebhook.Webhook.Until)

	// Generate a name from URL if not present
	name := caduceusWebhook.Webhook.Config.URL
	if name == "" {
		name = "webhook-" + item.ID[:8]
	}

	// If events is empty (all were ".*"), add a placeholder
	if len(events) == 0 {
		events = []string{"*"} // Use * to indicate "all events"
	}

	webhook := &domain.Webhook{
		ID:        item.ID,
		Name:      name,
		URL:       caduceusWebhook.Webhook.Config.URL,
		Events:    events,
		Filters:   filters,
		Active:    active,
		CreatedBy: caduceusWebhook.Webhook.RegisteredFromAddress,
		CreatedAt: caduceusWebhook.Webhook.Until.Add(-1 * time.Hour),
		UpdatedAt: caduceusWebhook.Webhook.Until.Add(-1 * time.Hour),
	}

	return webhook, nil
}

// ListWebhooks retrieves all webhooks from Argus
func (c *Client) ListWebhooks(ctx context.Context) ([]*domain.Webhook, error) {
	url := fmt.Sprintf("%s/api/v1/store/%s", c.baseURL, c.bucket)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.authToken))
	// Note: X-Xmidt-Owner header filters results by owner in Argus
	// Commenting out to retrieve all webhooks regardless of owner
	// req.Header.Set("X-Xmidt-Owner", c.owner)

	c.logger.Debug("Listing webhooks from Argus", "url", url, "bucket", c.bucket)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	bodyBytes, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("failed to read response body: %w", err)
	}

	c.logger.Debug("Argus response", "body", string(bodyBytes))

	var items []ArgusItem
	if err := json.Unmarshal(bodyBytes, &items); err != nil {
		c.logger.Error("Failed to decode Argus response", "error", err, "body", string(bodyBytes))
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	c.logger.Info("Retrieved items from Argus", "count", len(items))

	webhooks := make([]*domain.Webhook, 0, len(items))
	for _, item := range items {
		webhook, err := c.argusItemToWebhook(&item)
		if err != nil {
			c.logger.Warn("Failed to convert Argus item to webhook", "id", item.ID, "error", err)
			continue
		}
		c.logger.Info("Successfully converted Argus item to webhook", "id", webhook.ID, "url", webhook.URL, "events_count", len(webhook.Events))
		webhooks = append(webhooks, webhook)
	}

	c.logger.Info("Returning webhooks", "count", len(webhooks))
	return webhooks, nil
}

// GetWebhook retrieves a specific webhook from Argus
func (c *Client) GetWebhook(ctx context.Context, id string) (*domain.Webhook, error) {
	url := fmt.Sprintf("%s/api/v1/store/%s/%s", c.baseURL, c.bucket, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.authToken))
	// Note: X-Xmidt-Owner header filters results by owner in Argus
	// Commenting out to retrieve webhooks regardless of owner
	// req.Header.Set("X-Xmidt-Owner", c.owner)

	c.logger.Debug("Getting webhook from Argus", "url", url, "id", id)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, domain.ErrNotFound
	}

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	var item ArgusItem
	if err := json.NewDecoder(resp.Body).Decode(&item); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return c.argusItemToWebhook(&item)
}

// CreateWebhook creates a new webhook in Argus
func (c *Client) CreateWebhook(ctx context.Context, webhook *domain.Webhook) (*domain.Webhook, error) {
	if webhook.ID == "" {
		hash := sha256.Sum256([]byte(webhook.URL + webhook.Name))
		webhook.ID = hex.EncodeToString(hash[:])
	}

	item, err := c.webhookToArgusItem(webhook)
	if err != nil {
		return nil, fmt.Errorf("failed to convert webhook to Argus item: %w", err)
	}

	itemBytes, err := json.Marshal(item)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal item: %w", err)
	}

	c.logger.Info("Argus item to be created", "id", item.ID, "payload", string(itemBytes))

	url := fmt.Sprintf("%s/api/v1/store/%s/%s", c.baseURL, c.bucket, webhook.ID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(itemBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.authToken))
	// X-Xmidt-Owner header removed - API should modify/delete regardless of owner

	c.logger.Info("Creating webhook in Argus", "url", url, "id", webhook.ID, "payload_size", len(itemBytes))

	resp, err := c.httpClient.Do(req)
	if err != nil {
		c.logger.Error("Failed to create webhook in Argus", "error", err)
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusCreated {
		body, _ := io.ReadAll(resp.Body)
		c.logger.Error("Argus create webhook failed", "status", resp.StatusCode, "body", string(body))
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	c.logger.Info("Successfully created webhook in Argus", "id", webhook.ID)
	return webhook, nil
}

// UpdateWebhook updates an existing webhook in Argus
func (c *Client) UpdateWebhook(ctx context.Context, webhookID string, webhook *domain.Webhook) (*domain.Webhook, error) {
	// Ensure the webhook ID matches
	webhook.ID = webhookID

	item, err := c.webhookToArgusItem(webhook)
	if err != nil {
		return nil, fmt.Errorf("failed to convert webhook to Argus item: %w", err)
	}

	itemBytes, err := json.Marshal(item)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal item: %w", err)
	}

	url := fmt.Sprintf("%s/api/v1/store/%s/%s", c.baseURL, c.bucket, webhookID)

	req, err := http.NewRequestWithContext(ctx, http.MethodPut, url, bytes.NewReader(itemBytes))
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.authToken))
	// X-Xmidt-Owner header removed - API should modify/delete regardless of owner

	c.logger.Debug("Updating webhook in Argus", "url", url, "id", webhookID)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	return webhook, nil
}

// DeleteWebhook deletes a webhook from Argus
func (c *Client) DeleteWebhook(ctx context.Context, id string) error {
	url := fmt.Sprintf("%s/api/v1/store/%s/%s", c.baseURL, c.bucket, id)

	req, err := http.NewRequestWithContext(ctx, http.MethodDelete, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Authorization", fmt.Sprintf("Basic %s", c.authToken))
	// Note: X-Xmidt-Owner header filters operations by owner in Argus
	// Commenting out to allow deleting webhooks regardless of owner
	// req.Header.Set("X-Xmidt-Owner", c.owner)

	c.logger.Debug("Deleting webhook from Argus", "url", url, "id", id)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK && resp.StatusCode != http.StatusNoContent {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("unexpected status code: %d, body: %s", resp.StatusCode, string(body))
	}

	return nil
}

// Health checks the health of the Argus service
func (c *Client) Health(ctx context.Context) error {
	url := fmt.Sprintf("%s/health", c.healthURL)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return fmt.Errorf("failed to create health check request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("failed to execute health check request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("health check failed with status: %d", resp.StatusCode)
	}

	return nil
}
