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

// mockFirmwareClient implements XConfAdminClient interface for testing
type mockFirmwareClient struct {
	listFirmwareFunc func(ctx context.Context, model string) ([]*domain.FirmwareVersion, error)
	healthFunc       func(ctx context.Context) error
}

func (m *mockFirmwareClient) GetConfig(ctx context.Context, deviceID string) (*domain.Configuration, error) {
	return nil, errors.New("not implemented")
}

func (m *mockFirmwareClient) PutConfig(ctx context.Context, deviceID string, config *domain.Configuration) error {
	return errors.New("not implemented")
}

func (m *mockFirmwareClient) ListFirmware(ctx context.Context, model string) ([]*domain.FirmwareVersion, error) {
	if m.listFirmwareFunc != nil {
		return m.listFirmwareFunc(ctx, model)
	}
	return nil, errors.New("not implemented")
}

func (m *mockFirmwareClient) Health(ctx context.Context) error {
	if m.healthFunc != nil {
		return m.healthFunc(ctx)
	}
	return nil
}

func TestListFirmware(t *testing.T) {
	tests := []struct {
		name           string
		queryParams    string
		mockFirmware   []*domain.FirmwareVersion
		mockError      error
		expectedStatus int
		validateBody   func(*testing.T, []byte)
	}{
		{
			name:        "successful firmware listing without filter",
			queryParams: "",
			mockFirmware: []*domain.FirmwareVersion{
				{
					Version:     "2.0.1",
					Model:       "XB6",
					DownloadURL: "https://firmware.example.com/xb6-2.0.1.bin",
					Checksum:    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
					Size:        104857600,
				},
				{
					Version:     "2.0.0",
					Model:       "XB6",
					DownloadURL: "https://firmware.example.com/xb6-2.0.0.bin",
					Checksum:    "d3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b856",
					Size:        104857600,
				},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var firmware []*domain.FirmwareVersion
				if err := json.Unmarshal(body, &firmware); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(firmware) != 2 {
					t.Errorf("Expected 2 firmware versions, got %d", len(firmware))
				}
				if firmware[0].Version != "2.0.1" {
					t.Errorf("Expected version 2.0.1, got %s", firmware[0].Version)
				}
				if firmware[0].Model != "XB6" {
					t.Errorf("Expected model XB6, got %s", firmware[0].Model)
				}
			},
		},
		{
			name:        "successful firmware listing with model filter",
			queryParams: "?model=XB7",
			mockFirmware: []*domain.FirmwareVersion{
				{
					Version:     "3.0.0",
					Model:       "XB7",
					DownloadURL: "https://firmware.example.com/xb7-3.0.0.bin",
					Checksum:    "f3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b857",
					Size:        125829120,
				},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var firmware []*domain.FirmwareVersion
				if err := json.Unmarshal(body, &firmware); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(firmware) != 1 {
					t.Errorf("Expected 1 firmware version, got %d", len(firmware))
				}
				if firmware[0].Model != "XB7" {
					t.Errorf("Expected model XB7, got %s", firmware[0].Model)
				}
			},
		},
		{
			name:           "empty firmware list",
			queryParams:    "?model=NONEXISTENT",
			mockFirmware:   []*domain.FirmwareVersion{},
			mockError:      nil,
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var firmware []*domain.FirmwareVersion
				if err := json.Unmarshal(body, &firmware); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(firmware) != 0 {
					t.Errorf("Expected empty firmware list, got %d items", len(firmware))
				}
			},
		},
		{
			name:           "xconfadmin service unavailable",
			queryParams:    "",
			mockFirmware:   nil,
			mockError:      errors.New("connection refused"),
			expectedStatus: http.StatusServiceUnavailable,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Service unavailable\n" {
					t.Errorf("Expected 'Service unavailable' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:           "backend returns error",
			queryParams:    "",
			mockFirmware:   nil,
			mockError:      errors.New("internal server error"),
			expectedStatus: http.StatusServiceUnavailable,
			validateBody: func(t *testing.T, body []byte) {
				bodyStr := string(body)
				if bodyStr != "Service unavailable\n" {
					t.Errorf("Expected 'Service unavailable' error, got: %s", bodyStr)
				}
			},
		},
		{
			name:        "firmware with all optional fields",
			queryParams: "",
			mockFirmware: []*domain.FirmwareVersion{
				{
					Version:      "2.1.0",
					Model:        "XB6",
					DownloadURL:  "https://firmware.example.com/xb6-2.1.0.bin",
					Checksum:     "a3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b858",
					Size:         104857600,
					ReleaseNotes: "Critical security updates and bug fixes",
				},
			},
			expectedStatus: http.StatusOK,
			validateBody: func(t *testing.T, body []byte) {
				var firmware []*domain.FirmwareVersion
				if err := json.Unmarshal(body, &firmware); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if len(firmware) != 1 {
					t.Errorf("Expected 1 firmware version, got %d", len(firmware))
				}
				if firmware[0].ReleaseNotes != "Critical security updates and bug fixes" {
					t.Errorf("Expected release notes, got %s", firmware[0].ReleaseNotes)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock client
			mockClient := &mockFirmwareClient{
				listFirmwareFunc: func(ctx context.Context, model string) ([]*domain.FirmwareVersion, error) {
					if tt.mockError != nil {
						return nil, tt.mockError
					}
					return tt.mockFirmware, nil
				},
			}

			// Create handler
			handler := NewFirmwareHandler(mockClient, testLogger, testMetrics)

			// Create request
			req := httptest.NewRequest(http.MethodGet, "/v1/firmware"+tt.queryParams, nil)
			w := httptest.NewRecorder()

			// Execute request
			handler.ListFirmware(w, req)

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

func TestListFirmwareCaching(t *testing.T) {
	callCount := 0
	mockClient := &mockFirmwareClient{
		listFirmwareFunc: func(ctx context.Context, model string) ([]*domain.FirmwareVersion, error) {
			callCount++
			return []*domain.FirmwareVersion{
				{
					Version:     "2.0.1",
					Model:       "XB6",
					DownloadURL: "https://firmware.example.com/xb6-2.0.1.bin",
					Checksum:    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
					Size:        104857600,
				},
			}, nil
		},
	}

	handler := NewFirmwareHandler(mockClient, testLogger, testMetrics)

	// Make first request
	req1 := httptest.NewRequest(http.MethodGet, "/v1/firmware", nil)
	w1 := httptest.NewRecorder()
	handler.ListFirmware(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("First request failed with status %d", w1.Code)
	}

	// Make second request (should hit cache)
	req2 := httptest.NewRequest(http.MethodGet, "/v1/firmware", nil)
	w2 := httptest.NewRecorder()
	handler.ListFirmware(w2, req2)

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

func TestListFirmwareCachingWithDifferentModels(t *testing.T) {
	callCount := 0
	mockClient := &mockFirmwareClient{
		listFirmwareFunc: func(ctx context.Context, model string) ([]*domain.FirmwareVersion, error) {
			callCount++
			return []*domain.FirmwareVersion{
				{
					Version:     "2.0.1",
					Model:       model,
					DownloadURL: "https://firmware.example.com/" + model + "-2.0.1.bin",
					Checksum:    "e3b0c44298fc1c149afbf4c8996fb92427ae41e4649b934ca495991b7852b855",
					Size:        104857600,
				},
			}, nil
		},
	}

	handler := NewFirmwareHandler(mockClient, testLogger, testMetrics)

	// Request for XB6
	req1 := httptest.NewRequest(http.MethodGet, "/v1/firmware?model=XB6", nil)
	w1 := httptest.NewRecorder()
	handler.ListFirmware(w1, req1)

	// Request for XB7
	req2 := httptest.NewRequest(http.MethodGet, "/v1/firmware?model=XB7", nil)
	w2 := httptest.NewRecorder()
	handler.ListFirmware(w2, req2)

	// Different models should result in separate backend calls (separate cache keys)
	if callCount != 2 {
		t.Errorf("Expected backend to be called twice (different models), but was called %d times", callCount)
	}

	// Verify responses contain correct models
	var firmware1 []*domain.FirmwareVersion
	if err := json.Unmarshal(w1.Body.Bytes(), &firmware1); err != nil {
		t.Fatalf("Failed to unmarshal first response: %v", err)
	}
	if firmware1[0].Model != "XB6" {
		t.Errorf("Expected model XB6, got %s", firmware1[0].Model)
	}

	var firmware2 []*domain.FirmwareVersion
	if err := json.Unmarshal(w2.Body.Bytes(), &firmware2); err != nil {
		t.Fatalf("Failed to unmarshal second response: %v", err)
	}
	if firmware2[0].Model != "XB7" {
		t.Errorf("Expected model XB7, got %s", firmware2[0].Model)
	}
}
