package handlers

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
)

// mockCommandClient implements CommandClient interface for testing
type mockCommandClient struct {
	executeCommandFunc func(ctx context.Context, deviceID, commandType string, params map[string]interface{}) (*domain.Command, error)
	getCommandFunc     func(ctx context.Context, commandID string) (*domain.Command, error)
	listCommandsFunc   func(ctx context.Context, deviceID string, status domain.CommandStatus, limit, offset int) ([]*domain.Command, int, error)
	healthFunc         func(ctx context.Context) error
}

func (m *mockCommandClient) ExecuteCommand(ctx context.Context, deviceID, commandType string, params map[string]interface{}) (*domain.Command, error) {
	if m.executeCommandFunc != nil {
		return m.executeCommandFunc(ctx, deviceID, commandType, params)
	}
	return nil, fmt.Errorf("executeCommandFunc not implemented")
}

func (m *mockCommandClient) GetCommand(ctx context.Context, commandID string) (*domain.Command, error) {
	if m.getCommandFunc != nil {
		return m.getCommandFunc(ctx, commandID)
	}
	return nil, fmt.Errorf("getCommandFunc not implemented")
}

func (m *mockCommandClient) ListCommands(ctx context.Context, deviceID string, status domain.CommandStatus, limit, offset int) ([]*domain.Command, int, error) {
	if m.listCommandsFunc != nil {
		return m.listCommandsFunc(ctx, deviceID, status, limit, offset)
	}
	return nil, 0, fmt.Errorf("listCommandsFunc not implemented")
}

func (m *mockCommandClient) Health(ctx context.Context) error {
	if m.healthFunc != nil {
		return m.healthFunc(ctx)
	}
	return nil
}

// TestExecuteCommand tests the ExecuteCommand handler
func TestExecuteCommand(t *testing.T) {
	tests := []struct {
		name           string
		deviceID       string
		requestBody    interface{}
		mockCommand    *domain.Command
		mockError      error
		expectedStatus int
		expectedInBody string
	}{
		{
			name:     "successful_command_execution",
			deviceID: "11:22:33:44:55:66",
			requestBody: map[string]interface{}{
				"type": "reboot",
				"parameters": map[string]interface{}{
					"reason": "user_request",
				},
			},
			mockCommand: &domain.Command{
				ID:       "550e8400-e29b-41d4-a716-446655440000",
				DeviceID: "11:22:33:44:55:66",
				Type:     "reboot",
				Parameters: map[string]interface{}{
					"reason": "user_request",
				},
				Status:    domain.CommandStatusPending,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectedStatus: http.StatusAccepted,
			expectedInBody: "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:     "invalid_MAC_address_format",
			deviceID: "invalid-mac",
			requestBody: map[string]interface{}{
				"type": "reboot",
			},
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "invalid device id",
		},
		{
			name:     "missing_command_type",
			deviceID: "11:22:33:44:55:66",
			requestBody: map[string]interface{}{
				"parameters": map[string]interface{}{},
			},
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "command type is required",
		},
		{
			name:     "empty_command_type",
			deviceID: "11:22:33:44:55:66",
			requestBody: map[string]interface{}{
				"type": "",
			},
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "command type is required",
		},
		{
			name:           "malformed_JSON_request",
			deviceID:       "11:22:33:44:55:66",
			requestBody:    `{invalid json}`,
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "invalid",
		},
		{
			name:     "backend_service_unavailable",
			deviceID: "11:22:33:44:55:66",
			requestBody: map[string]interface{}{
				"type": "reboot",
			},
			mockError:      fmt.Errorf("service unavailable"),
			expectedStatus: http.StatusServiceUnavailable,
			expectedInBody: "service unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock client
			mockClient := &mockCommandClient{
				executeCommandFunc: func(ctx context.Context, deviceID, commandType string, params map[string]interface{}) (*domain.Command, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					if tt.mockCommand != nil {
						return tt.mockCommand, nil
					}
					return nil, nil
				},
			}

			// Create handler
			handler := NewCommandHandler(mockClient, testLogger, testMetrics)

			// Create request body
			var body []byte
			if str, ok := tt.requestBody.(string); ok {
				body = []byte(str)
			} else {
				body, _ = json.Marshal(tt.requestBody)
			}

			// Create request
			req := httptest.NewRequest(http.MethodPost, fmt.Sprintf("/v1/devices/%s/commands", tt.deviceID), bytes.NewReader(body))
			req.SetPathValue("deviceId", tt.deviceID) // Fixed: camelCase to match route

			// Create response recorder
			rec := httptest.NewRecorder() // Call handler
			handler.ExecuteCommand(rec, req)

			// Check status code
			if rec.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// Check response body contains expected text
			bodyStr := strings.ToLower(rec.Body.String())
			expectedStr := strings.ToLower(tt.expectedInBody)
			if !strings.Contains(bodyStr, expectedStr) {
				t.Errorf("Expected body to contain %q, got: %s", tt.expectedInBody, rec.Body.String())
			}
		})
	}
}

// TestGetCommand tests the GetCommand handler
func TestGetCommand(t *testing.T) {
	tests := []struct {
		name           string
		commandID      string
		mockCommand    *domain.Command
		mockError      error
		expectedStatus int
		expectedInBody string
	}{
		{
			name:      "command_found",
			commandID: "550e8400-e29b-41d4-a716-446655440000",
			mockCommand: &domain.Command{
				ID:        "550e8400-e29b-41d4-a716-446655440000",
				DeviceID:  "11:22:33:44:55:66",
				Type:      "reboot",
				Status:    domain.CommandStatusCompleted,
				CreatedAt: time.Now(),
				UpdatedAt: time.Now(),
			},
			expectedStatus: http.StatusOK,
			expectedInBody: "550e8400-e29b-41d4-a716-446655440000",
		},
		{
			name:           "command_not_found",
			commandID:      "99999999-9999-9999-9999-999999999999",
			mockError:      domain.ErrNotFound,
			expectedStatus: http.StatusNotFound,
			expectedInBody: "not found",
		},
		{
			name:           "invalid_command_ID_format",
			commandID:      "invalid-uuid",
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "invalid command id",
		},
		{
			name:           "service_unavailable",
			commandID:      "550e8400-e29b-41d4-a716-446655440000",
			mockError:      fmt.Errorf("service unavailable"),
			expectedStatus: http.StatusServiceUnavailable,
			expectedInBody: "service unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock client
			mockClient := &mockCommandClient{
				getCommandFunc: func(ctx context.Context, commandID string) (*domain.Command, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					if tt.mockCommand != nil {
						return tt.mockCommand, nil
					}
					return nil, nil
				},
			}

			// Create handler
			handler := NewCommandHandler(mockClient, testLogger, testMetrics)

			// Create request
			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/v1/commands/%s", tt.commandID), nil)
			req.SetPathValue("commandID", tt.commandID)

			// Create response recorder
			rec := httptest.NewRecorder()

			// Call handler
			handler.GetCommand(rec, req)

			// Check status code
			if rec.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// Check response body contains expected text
			bodyStr := strings.ToLower(rec.Body.String())
			expectedStr := strings.ToLower(tt.expectedInBody)
			if !strings.Contains(bodyStr, expectedStr) {
				t.Errorf("Expected body to contain %q, got: %s", tt.expectedInBody, rec.Body.String())
			}
		})
	}
}

// TestListCommands tests the ListCommands handler
func TestListCommands(t *testing.T) {
	tests := []struct {
		name           string
		deviceID       string
		queryParams    map[string]string
		mockCommands   []*domain.Command
		mockTotal      int
		mockError      error
		expectedStatus int
		expectedInBody string
	}{
		{
			name:     "list_all_commands",
			deviceID: "11:22:33:44:55:66",
			mockCommands: []*domain.Command{
				{
					ID:        "cmd-1",
					DeviceID:  "11:22:33:44:55:66",
					Type:      "reboot",
					Status:    domain.CommandStatusCompleted,
					CreatedAt: time.Now(),
				},
				{
					ID:        "cmd-2",
					DeviceID:  "11:22:33:44:55:66",
					Type:      "config_change",
					Status:    domain.CommandStatusPending,
					CreatedAt: time.Now(),
				},
			},
			mockTotal:      2,
			expectedStatus: http.StatusOK,
			expectedInBody: "cmd-1",
		},
		{
			name:     "filter_by_status",
			deviceID: "11:22:33:44:55:66",
			queryParams: map[string]string{
				"status": "pending",
			},
			mockCommands: []*domain.Command{
				{
					ID:        "cmd-2",
					DeviceID:  "11:22:33:44:55:66",
					Type:      "config_change",
					Status:    domain.CommandStatusPending,
					CreatedAt: time.Now(),
				},
			},
			mockTotal:      1,
			expectedStatus: http.StatusOK,
			expectedInBody: "pending",
		},
		{
			name:     "pagination",
			deviceID: "11:22:33:44:55:66",
			queryParams: map[string]string{
				"limit":  "10",
				"offset": "0",
			},
			mockCommands:   []*domain.Command{},
			mockTotal:      0,
			expectedStatus: http.StatusOK,
			expectedInBody: "\"total\":0",
		},
		{
			name:           "invalid_MAC_address",
			deviceID:       "invalid-mac",
			expectedStatus: http.StatusBadRequest,
			expectedInBody: "invalid device id",
		},
		{
			name:           "service_unavailable",
			deviceID:       "11:22:33:44:55:66",
			mockError:      fmt.Errorf("service unavailable"),
			expectedStatus: http.StatusServiceUnavailable,
			expectedInBody: "service unavailable",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock client
			mockClient := &mockCommandClient{
				listCommandsFunc: func(ctx context.Context, deviceID string, status domain.CommandStatus, limit, offset int) ([]*domain.Command, int, error) {
					if tt.mockError != nil {
						return nil, 0, tt.mockError
					}
					return tt.mockCommands, tt.mockTotal, nil
				},
			}

			// Create handler
			handler := NewCommandHandler(mockClient, testLogger, testMetrics)

			// Build URL with query params
			url := fmt.Sprintf("/v1/devices/%s/commands", tt.deviceID)
			if len(tt.queryParams) > 0 {
				params := []string{}
				for k, v := range tt.queryParams {
					params = append(params, fmt.Sprintf("%s=%s", k, v))
				}
				url += "?" + strings.Join(params, "&")
			}

			// Create request
			req := httptest.NewRequest(http.MethodGet, url, nil)
			req.SetPathValue("deviceId", tt.deviceID) // Fixed: camelCase to match route

			// Create response recorder
			rec := httptest.NewRecorder() // Call handler
			handler.ListCommands(rec, req)

			// Check status code
			if rec.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// Check response body contains expected text
			bodyStr := strings.ToLower(rec.Body.String())
			expectedStr := strings.ToLower(tt.expectedInBody)
			if !strings.Contains(bodyStr, expectedStr) {
				t.Errorf("Expected body to contain %q, got: %s", tt.expectedInBody, rec.Body.String())
			}
		})
	}
}
