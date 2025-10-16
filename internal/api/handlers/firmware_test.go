package handlers

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stepherg/devicemgr/internal/domain"
)

// mockFirmwareClient implements the subset of FirmwareConfigClient needed for these tests
type mockFirmwareClient struct {
	listConfigsFunc func(ctx context.Context) ([]*domain.FirmwareConfig, error)
}

func (m *mockFirmwareClient) ListFirmwareConfigs(ctx context.Context) ([]*domain.FirmwareConfig, error) {
	if m.listConfigsFunc != nil {
		return m.listConfigsFunc(ctx)
	}
	return nil, errors.New("not implemented")
}

func (m *mockFirmwareClient) GetFirmwareConfig(ctx context.Context, id string) (*domain.FirmwareConfig, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) CreateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) UpdateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) DeleteFirmwareConfig(ctx context.Context, id string) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) GetFirmwareConfigsByModel(ctx context.Context, modelID string) ([]*domain.FirmwareConfig, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) FilterFirmwareConfigs(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareConfig, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) BulkCreateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) BulkUpdateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) ListFirmwareRules(ctx context.Context) ([]*domain.FirmwareRule, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) GetFirmwareRule(ctx context.Context, id string) (*domain.FirmwareRule, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) CreateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) UpdateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) DeleteFirmwareRule(ctx context.Context, id string) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) FilterFirmwareRules(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareRule, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) BulkCreateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) BulkUpdateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) ListFirmwareRuleTemplates(ctx context.Context) ([]*domain.FirmwareRuleTemplate, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) GetFirmwareRuleTemplate(ctx context.Context, id string) (*domain.FirmwareRuleTemplate, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) CreateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) UpdateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) DeleteFirmwareRuleTemplate(ctx context.Context, id string) error {
	return errors.New("not implemented")
}
func (m *mockFirmwareClient) ExportFirmwareRuleTemplate(ctx context.Context, id string) ([]byte, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) ExportAllFirmwareRuleTemplates(ctx context.Context) ([]byte, error) {
	return nil, errors.New("not implemented")
}
func (m *mockFirmwareClient) ImportFirmwareRuleTemplate(ctx context.Context, data []byte) error {
	return errors.New("not implemented")
}

func TestListFirmwareConfigs(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		mockConfigs    []*domain.FirmwareConfig
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:        "successful firmware configs listing",
			queryParams: "",
			mockConfigs: []*domain.FirmwareConfig{
				{ID: "cfg-1", FirmwareVersion: "2.0.1", Model: "XB6"},
				{ID: "cfg-2", FirmwareVersion: "2.0.0", Model: "XB6"},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var configs []*domain.FirmwareConfig
				if err := json.Unmarshal(body, &configs); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(configs) != 2 {
					t.Errorf("Expected 2 firmware configs, got %d", len(configs))
				}
				if configs[0].FirmwareVersion != "2.0.1" {
					t.Errorf("Expected version 2.0.1, got %s", configs[0].FirmwareVersion)
				}
			},
		},
		{
			name:           "empty firmware config list",
			queryParams:    "?model=NONEXISTENT",
			mockConfigs:    []*domain.FirmwareConfig{},
			mockError:      nil,
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var configs []*domain.FirmwareConfig
				if err := json.Unmarshal(body, &configs); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(configs) != 0 {
					t.Errorf("Expected empty firmware config list, got %d items", len(configs))
				}
			},
		},
		{
			name:           "service unavailable",
			queryParams:    "",
			mockConfigs:    nil,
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
			// Create mock client
			mockClient := &mockFirmwareClient{
				listConfigsFunc: func(ctx context.Context) ([]*domain.FirmwareConfig, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockConfigs, nil
				},
			}

			// Create handler
			handler := NewFirmwareHandler(mockClient, testLogger, testMetrics)

			// Create request for configs endpoint
			req := httptest.NewRequest(http.MethodGet, "/api/v1/firmware/configs"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			// Execute request
			handler.ListFirmwareConfigs(w, req)

			// Verify status code
			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// Validate response body
			if tt.validateBody != nil {
				tt.validateBody(t, w.Body.Bytes())
			}

			// Verify Content-Type for successful requests
			if tt.expectedStatus == http.StatusOK {
				contentType := w.Header().Get("Content-Type")
				if contentType != "application/json" {
					t.Errorf("Expected Content-Type 'application/json', got '%s'", contentType)
				}
			}
		})
	}
}

func TestListFirmwareConfigsCaching(t *testing.T) {
	callCount := 0
	mockClient := &mockFirmwareClient{
		listConfigsFunc: func(ctx context.Context) ([]*domain.FirmwareConfig, error) {
			callCount++
			return []*domain.FirmwareConfig{{ID: "cfg-1", FirmwareVersion: "2.0.1", Model: "XB6"}}, nil
		},
	}

	handler := NewFirmwareHandler(mockClient, testLogger, testMetrics)

	// Make first request
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/firmware/configs", nil)
	w1 := httptest.NewRecorder()
	handler.ListFirmwareConfigs(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("First request failed with status %d", w1.Code)
	}

	// Make second request (should hit cache)
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/firmware/configs", nil)
	w2 := httptest.NewRecorder()
	handler.ListFirmwareConfigs(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("Second request failed with status %d", w2.Code)
	}

	// Verify caching: backend should only be called once
	if callCount != 1 {
		t.Errorf("Expected backend to be called once (cached), but was called %d times", callCount)
	}

	// Verify both responses are identical
	if w1.Body.String() != w2.Body.String() {
		t.Error("Cached response differs from original response")
	}
}

func TestListFirmwareConfigsNoModelIsolation(t *testing.T) {
	callCount := 0
	mockClient := &mockFirmwareClient{
		listConfigsFunc: func(ctx context.Context) ([]*domain.FirmwareConfig, error) {
			callCount++
			return []*domain.FirmwareConfig{{ID: "cfg-1", FirmwareVersion: "2.0.1", Model: "XB6"}}, nil
		},
	}

	handler := NewFirmwareHandler(mockClient, testLogger, testMetrics)

	// First request
	req1 := httptest.NewRequest(http.MethodGet, "/api/v1/firmware/configs", nil)
	w1 := httptest.NewRecorder()
	handler.ListFirmwareConfigs(w1, req1)

	// Second request
	req2 := httptest.NewRequest(http.MethodGet, "/api/v1/firmware/configs", nil)
	w2 := httptest.NewRecorder()
	handler.ListFirmwareConfigs(w2, req2)

	// Expect caching across calls since no model isolation is used in this handler
	if callCount != 1 {
		t.Errorf("Expected backend to be called once (cached), but was called %d times", callCount)
	}

	// Verify responses contain correct models
	var configs1 []*domain.FirmwareConfig
	if err := json.Unmarshal(w1.Body.Bytes(), &configs1); err != nil {
		t.Fatalf("Failed to unmarshal first response: %v", err)
	}
	if configs1[0].Model == "" {
		t.Errorf("Expected model set in config, got empty")
	}

	var configs2 []*domain.FirmwareConfig
	if err := json.Unmarshal(w2.Body.Bytes(), &configs2); err != nil {
		t.Fatalf("Failed to unmarshal second response: %v", err)
	}
	if configs2[0].Model == "" {
		t.Errorf("Expected model set in config, got empty")
	}
}
