package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stepherg/devicemgr/internal/domain"
)

// mockWebhookClient implements WebhookClient interface for testing
type mockWebhookClient struct {
	listWebhooksFunc  func(ctx context.Context) ([]*domain.Webhook, error)
	getWebhookFunc    func(ctx context.Context, webhookID string) (*domain.Webhook, error)
	createWebhookFunc func(ctx context.Context, webhook *domain.Webhook) (*domain.Webhook, error)
	updateWebhookFunc func(ctx context.Context, webhookID string, webhook *domain.Webhook) (*domain.Webhook, error)
	deleteWebhookFunc func(ctx context.Context, webhookID string) error
	healthFunc        func(ctx context.Context) error
}

func (m *mockWebhookClient) ListWebhooks(ctx context.Context) ([]*domain.Webhook, error) {
	if m.listWebhooksFunc != nil {
		return m.listWebhooksFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *mockWebhookClient) GetWebhook(ctx context.Context, webhookID string) (*domain.Webhook, error) {
	if m.getWebhookFunc != nil {
		return m.getWebhookFunc(ctx, webhookID)
	}
	return nil, errors.New("not implemented")
}

func (m *mockWebhookClient) CreateWebhook(ctx context.Context, webhook *domain.Webhook) (*domain.Webhook, error) {
	if m.createWebhookFunc != nil {
		return m.createWebhookFunc(ctx, webhook)
	}
	return nil, errors.New("not implemented")
}

func (m *mockWebhookClient) UpdateWebhook(ctx context.Context, webhookID string, webhook *domain.Webhook) (*domain.Webhook, error) {
	if m.updateWebhookFunc != nil {
		return m.updateWebhookFunc(ctx, webhookID, webhook)
	}
	return nil, errors.New("not implemented")
}

func (m *mockWebhookClient) DeleteWebhook(ctx context.Context, webhookID string) error {
	if m.deleteWebhookFunc != nil {
		return m.deleteWebhookFunc(ctx, webhookID)
	}
	return errors.New("not implemented")
}

func (m *mockWebhookClient) Health(ctx context.Context) error {
	if m.healthFunc != nil {
		return m.healthFunc(ctx)
	}
	return nil
}

func TestListWebhooks(t *testing.T) {
	tests := []struct {
		name           string
		mockWebhooks   []*domain.Webhook
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name: "successful webhook listing",
			mockWebhooks: []*domain.Webhook{
				{
					ID:        "550e8400-e29b-41d4-a716-446655440001",
					Name:      "Device Status Webhook",
					URL:       "https://example.com/webhooks/device-status",
					Events:    []string{"device.online", "device.offline"},
					Active:    true,
					CreatedBy: "admin@example.com",
				},
				{
					ID:     "550e8400-e29b-41d4-a716-446655440002",
					Name:   "Firmware Update Webhook",
					URL:    "https://example.com/webhooks/firmware",
					Events: []string{"device.firmware_updated"},
					Active: true,
				},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var webhooks []*domain.Webhook
				if err := json.Unmarshal(body, &webhooks); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(webhooks) != 2 {
					t.Errorf("Expected 2 webhooks, got %d", len(webhooks))
				}
				if webhooks[0].Name != "Device Status Webhook" {
					t.Errorf("Expected webhook name 'Device Status Webhook', got %s", webhooks[0].Name)
				}
			},
		},
		{
			name:           "empty webhook list",
			mockWebhooks:   []*domain.Webhook{},
			mockError:      nil,
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var webhooks []*domain.Webhook
				if err := json.Unmarshal(body, &webhooks); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(webhooks) != 0 {
					t.Errorf("Expected empty webhook list, got %d items", len(webhooks))
				}
			},
		},
		{
			name:           "backend service unavailable",
			mockWebhooks:   nil,
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Service unavailable\n" {
					t.Errorf("Expected 'Service unavailable' error, got: %s", bodyStr)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockWebhookClient{
				listWebhooksFunc: func(ctx context.Context) ([]*domain.Webhook, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockWebhooks, nil
				},
			}

			handler := NewWebhookHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, "/v1/webhooks", nil)
			w := httptest.NewRecorder()

			handler.ListWebhooks(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestGetWebhook(t *testing.T) {
	tests := []struct {
		name           string
		webhookID      string
		mockWebhook    *domain.Webhook
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:      "successful webhook retrieval",
			webhookID: "550e8400-e29b-41d4-a716-446655440001",
			mockWebhook: &domain.Webhook{
				ID:     "550e8400-e29b-41d4-a716-446655440001",
				Name:   "Device Status Webhook",
				URL:    "https://example.com/webhooks/device-status",
				Events: []string{"device.online", "device.offline"},
				Active: true,
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var webhook domain.Webhook
				if err := json.Unmarshal(body, &webhook); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if webhook.ID != "550e8400-e29b-41d4-a716-446655440001" {
					t.Errorf("Expected webhook ID '550e8400-e29b-41d4-a716-446655440001', got %s", webhook.ID)
				}
			},
		},
		{
			name:           "webhook not found",
			webhookID:      "00000000-0000-0000-0000-000000000000",
			mockWebhook:    nil,
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Webhook not found\n" {
					t.Errorf("Expected 'Webhook not found' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "invalid webhook ID format",
			webhookID:      "invalid-uuid",
			mockWebhook:    nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Invalid webhook ID format\n" {
					t.Errorf("Expected 'Invalid webhook ID format' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "backend service unavailable",
			webhookID:      "550e8400-e29b-41d4-a716-446655440001",
			mockWebhook:    nil,
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Service unavailable\n" {
					t.Errorf("Expected 'Service unavailable' error, got: %s", bodyStr)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockWebhookClient{
				getWebhookFunc: func(ctx context.Context, webhookID string) (*domain.Webhook, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockWebhook, nil
				},
			}

			handler := NewWebhookHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, "/v1/webhooks/"+tt.webhookID, nil)
			req.SetPathValue("webhookId", tt.webhookID)
			w := httptest.NewRecorder()

			handler.GetWebhook(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestCreateWebhook(t *testing.T) {
	tests := []struct {
		name           string
		requestBody    interface{}
		mockWebhook    *domain.Webhook
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name: "successful webhook creation",
			requestBody: map[string]interface{}{
				"name":   "New Webhook",
				"url":    "https://example.com/webhook",
				"events": []string{"device.online"},
			},
			mockWebhook: &domain.Webhook{
				ID:     "550e8400-e29b-41d4-a716-446655440001",
				Name:   "New Webhook",
				URL:    "https://example.com/webhook",
				Events: []string{"device.online"},
				Active: true,
			},
			expectedStatus: http.StatusCreated,
			validateBody: func(t *testing.T, body []byte) {
				var webhook domain.Webhook
				if err := json.Unmarshal(body, &webhook); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if webhook.Name != "New Webhook" {
					t.Errorf("Expected webhook name 'New Webhook', got %s", webhook.Name)
				}
			},
		},
		{
			name: "missing required fields",
			requestBody: map[string]interface{}{
				"url": "https://example.com/webhook",
			},
			mockWebhook:    nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Name and events are required\n" {
					t.Errorf("Expected validation error, got: %s", bodyStr)
				}
			},
		},
		{
			name: "invalid URL format",
			requestBody: map[string]interface{}{
				"name":   "Invalid Webhook",
				"url":    "not-a-valid-url",
				"events": []string{"device.online"},
			},
			mockWebhook:    nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Invalid URL format\n" {
					t.Errorf("Expected URL validation error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "malformed JSON request",
			requestBody:    "invalid json",
			mockWebhook:    nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Invalid request body\n" {
					t.Errorf("Expected JSON parse error, got: %s", bodyStr)
				}
			},
		},
		{
			name: "backend service unavailable",
			requestBody: map[string]interface{}{
				"name":   "New Webhook",
				"url":    "https://example.com/webhook",
				"events": []string{"device.online"},
			},
			mockWebhook:    nil,
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Service unavailable\n" {
					t.Errorf("Expected service unavailable error, got: %s", bodyStr)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var reqBody []byte
			var err error
			if str, ok := tt.requestBody.(string); ok {
				reqBody = []byte(str)
			} else {
				reqBody, err = json.Marshal(tt.requestBody)
				if err != nil {
					t.Fatalf("Failed to marshal request body: %v", err)
				}
			}

			mockClient := &mockWebhookClient{
				createWebhookFunc: func(ctx context.Context, webhook *domain.Webhook) (*domain.Webhook, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockWebhook, nil
				},
			}

			handler := NewWebhookHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodPost, "/v1/webhooks", bytes.NewReader(reqBody))
			w := httptest.NewRecorder()

			handler.CreateWebhook(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestUpdateWebhook(t *testing.T) {
	tests := []struct {
		name           string
		webhookID      string
		requestBody    interface{}
		mockWebhook    *domain.Webhook
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:      "successful webhook update",
			webhookID: "550e8400-e29b-41d4-a716-446655440001",
			requestBody: map[string]interface{}{
				"name":   "Updated Webhook",
				"url":    "https://example.com/updated",
				"events": []string{"device.online", "device.offline"},
			},
			mockWebhook: &domain.Webhook{
				ID:     "550e8400-e29b-41d4-a716-446655440001",
				Name:   "Updated Webhook",
				URL:    "https://example.com/updated",
				Events: []string{"device.online", "device.offline"},
				Active: true,
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var webhook domain.Webhook
				if err := json.Unmarshal(body, &webhook); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if webhook.Name != "Updated Webhook" {
					t.Errorf("Expected webhook name 'Updated Webhook', got %s", webhook.Name)
				}
			},
		},
		{
			name:      "webhook not found",
			webhookID: "00000000-0000-0000-0000-000000000000",
			requestBody: map[string]interface{}{
				"name":   "Updated Webhook",
				"url":    "https://example.com/updated",
				"events": []string{"device.online"},
			},
			mockWebhook:    nil,
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Webhook not found\n" {
					t.Errorf("Expected 'Webhook not found' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "invalid webhook ID format",
			webhookID:      "invalid-uuid",
			requestBody:    map[string]interface{}{},
			mockWebhook:    nil,
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Invalid webhook ID format\n" {
					t.Errorf("Expected 'Invalid webhook ID format' error, got: %s", bodyStr)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			reqBody, err := json.Marshal(tt.requestBody)
			if err != nil {
				t.Fatalf("Failed to marshal request body: %v", err)
			}

			mockClient := &mockWebhookClient{
				updateWebhookFunc: func(ctx context.Context, webhookID string, webhook *domain.Webhook) (*domain.Webhook, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockWebhook, nil
				},
			}

			handler := NewWebhookHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodPut, "/v1/webhooks/"+tt.webhookID, bytes.NewReader(reqBody))
			req.SetPathValue("webhookId", tt.webhookID)
			w := httptest.NewRecorder()

			handler.UpdateWebhook(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}

func TestDeleteWebhook(t *testing.T) {
	tests := []struct {
		name           string
		webhookID      string
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:           "successful webhook deletion",
			webhookID:      "550e8400-e29b-41d4-a716-446655440001",
			mockError:      nil,
			expectedStatus: http.StatusNoContent,
			validateBody: func(t *testing.T, body []byte) {
				if len(body) != 0 {
					t.Errorf("Expected empty body for 204 response, got: %s", string(body))
				}
			},
		},
		{
			name:           "webhook not found",
			webhookID:      "00000000-0000-0000-0000-000000000000",
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Webhook not found\n" {
					t.Errorf("Expected 'Webhook not found' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "invalid webhook ID format",
			webhookID:      "invalid-uuid",
			mockError:      nil,
			expectedStatus: http.StatusBadRequest,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Invalid webhook ID format\n" {
					t.Errorf("Expected 'Invalid webhook ID format' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "backend service unavailable",
			webhookID:      "550e8400-e29b-41d4-a716-446655440001",
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Service unavailable\n" {
					t.Errorf("Expected service unavailable error, got: %s", bodyStr)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			mockClient := &mockWebhookClient{
				deleteWebhookFunc: func(ctx context.Context, webhookID string) error {
					return tt.mockError
				},
			}

			handler := NewWebhookHandler(mockClient, testLogger, testMetrics)
			req := httptest.NewRequest(http.MethodDelete, "/v1/webhooks/"+tt.webhookID, nil)
			req.SetPathValue("webhookId", tt.webhookID)
			w := httptest.NewRecorder()

			handler.DeleteWebhook(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}
		})
	}
}
