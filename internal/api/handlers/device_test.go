package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stepherg/devicemgr/internal/backend/talaria"
	"github.com/stepherg/devicemgr/internal/backend/tr1d1um"
	"github.com/stepherg/devicemgr/internal/device"
	"github.com/stepherg/devicemgr/internal/domain"
)

// Note: handlers expect context key "deviceID" (string) as set by router

// T058: Contract test for GET /devices/{deviceId}
func TestGetDevice(t *testing.T) {
	tests := []struct {
		name           string
		deviceID       string
		mockResponse   interface{}
		mockStatusCode int
		wantStatus     int
		wantError      bool
		checkResponse  func(t *testing.T, body string)
	}{
		{
			name:     "valid device with normalized MAC",
			deviceID: "112233445566",
			mockResponse: &talaria.DeviceListResponse{ // We will marshal manually in server
				Devices: []talaria.DeviceListItem{
					{
						ID:      "mac:112233445566",
						Pending: 0,
						Statistics: talaria.DeviceListStatistics{
							BytesSent:        10,
							MessagesSent:     1,
							BytesReceived:    20,
							MessagesReceived: 2,
							ConnectedAt:      time.Now(),
							UpTime:           "1h0m0s",
						},
					},
				},
			},
			mockStatusCode: http.StatusOK,
			wantStatus:     http.StatusOK,
			wantError:      false,
			checkResponse: func(t *testing.T, body string) {
				var got device.Device
				if err := json.Unmarshal([]byte(body), &got); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if got.ID != "112233445566" {
					t.Errorf("Expected device ID 112233445566, got %s", got.ID)
				}
				if got.ConnectionState != "online" {
					t.Errorf("Expected connection state online, got %s", got.ConnectionState)
				}
			},
		},
		{
			name:           "device not found",
			deviceID:       "999999999999",
			mockResponse:   nil,
			mockStatusCode: http.StatusNotFound,
			wantStatus:     http.StatusNotFound,
			wantError:      true,
			checkResponse: func(t *testing.T, body string) {
				if !strings.Contains(body, "not found") && !strings.Contains(body, "Not Found") {
					t.Errorf("Expected 'not found' error message, got: %s", body)
				}
			},
		},
		{
			name:           "invalid MAC address format",
			deviceID:       "invalid-mac",
			mockResponse:   nil,
			mockStatusCode: http.StatusBadRequest,
			wantStatus:     http.StatusBadRequest,
			wantError:      true,
			checkResponse: func(t *testing.T, body string) {
				if !strings.Contains(body, "invalid") && !strings.Contains(body, "Invalid") {
					t.Errorf("Expected 'invalid' error message, got: %s", body)
				}
			},
		},
		{
			name:           "backend service unavailable (circuit breaker open)",
			deviceID:       "112233445566",
			mockResponse:   nil,
			mockStatusCode: http.StatusServiceUnavailable,
			wantStatus:     http.StatusServiceUnavailable,
			wantError:      true,
			checkResponse: func(t *testing.T, body string) {
				if !strings.Contains(body, "unavailable") && !strings.Contains(body, "Unavailable") {
					t.Errorf("Expected 'unavailable' error message, got: %s", body)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock Talaria server
			mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				// Device handler's Talaria client calls /api/v2/devices
				if r.URL.Path != "/api/v2/devices" {
					t.Errorf("Expected path /api/v2/devices, got %s", r.URL.Path)
				}
				w.WriteHeader(tt.mockStatusCode)
				if tt.mockResponse != nil {
					// Marshal the list response
					json.NewEncoder(w).Encode(tt.mockResponse)
				}
			}))
			defer mockServer.Close()

			// Create test dependencies
			logger := testLogger

			// Create Talaria client with mock server URL
			talariaClient, err := talaria.NewClient(mockServer.URL, "test-auth", logger, testMetrics)
			if err != nil {
				t.Fatalf("Failed to create Talaria client: %v", err)
			}

			// Create device handler
			// Use nil tr1d1um client and nil registry for this unit-level test
			var trClient *tr1d1um.Client = nil
			var registry *device.Registry = nil
			handler := NewDeviceHandler(talariaClient, trClient, registry, logger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/devices/%s", tt.deviceID), nil)
			req = req.WithContext(context.WithValue(req.Context(), "deviceID", tt.deviceID))

			// Record response
			w := httptest.NewRecorder()

			// Execute handler
			handler.GetDevice(w, req)

			// Check status code
			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}

			// Check response body
			if tt.checkResponse != nil {
				tt.checkResponse(t, w.Body.String())
			}
		})
	}
}

// T059: Contract test for GET /devices/{deviceId}/status
func TestGetDeviceStatus(t *testing.T) {
	tests := []struct {
		name           string
		deviceID       string
		mockResponse   *talaria.DeviceStatsResponse
		mockStatusCode int
		wantStatus     int
		wantCacheHit   bool
		checkResponse  func(t *testing.T, body string)
	}{
		{
			name:     "valid device status",
			deviceID: "112233445566",
			mockResponse: &talaria.DeviceStatsResponse{
				DeviceID: "11:22:33:44:55:66",
				Pending:  0,
				Statistics: talaria.DeviceStatistics{
					BytesSent:        1048576,
					MessagesSent:     100,
					BytesReceived:    2097152,
					MessagesReceived: 150,
					ConnectedAt:      time.Now().Add(-10 * time.Second),
					UpTime:           "24h0m0s",
				},
			},
			mockStatusCode: http.StatusOK,
			wantStatus:     http.StatusOK,
			wantCacheHit:   false,
			checkResponse: func(t *testing.T, body string) {
				var status domain.DeviceStatus
				if err := json.Unmarshal([]byte(body), &status); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if status.DeviceID != "112233445566" {
					t.Errorf("Expected device ID 112233445566, got %s", status.DeviceID)
				}
				if status.ConnectionState != domain.ConnectionStateOnline {
					t.Errorf("Expected connection state online, got %s", status.ConnectionState)
				}
				if status.Uptime != 86400 {
					t.Errorf("Expected uptime 86400, got %d", status.Uptime)
				}
			},
		},
		{
			name:           "device not found",
			deviceID:       "999999999999",
			mockResponse:   nil,
			mockStatusCode: http.StatusNotFound,
			wantStatus:     http.StatusNotFound,
			wantCacheHit:   false,
			checkResponse: func(t *testing.T, body string) {
				if !strings.Contains(body, "not found") && !strings.Contains(body, "Not Found") {
					t.Errorf("Expected 'not found' error message, got: %s", body)
				}
			},
		},
		{
			name:           "circuit breaker open",
			deviceID:       "112233445566",
			mockResponse:   nil,
			mockStatusCode: http.StatusServiceUnavailable,
			wantStatus:     http.StatusServiceUnavailable,
			wantCacheHit:   false,
			checkResponse: func(t *testing.T, body string) {
				if !strings.Contains(body, "unavailable") && !strings.Contains(body, "circuit") {
					t.Errorf("Expected 'unavailable' or 'circuit' error message, got: %s", body)
				}
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock Talaria server
			callCount := 0
			mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				callCount++
				expectedPath := fmt.Sprintf("/api/v2/device/%s/stat", "mac:"+tt.deviceID)
				if r.URL.Path != expectedPath {
					t.Errorf("Expected path %s, got %s", expectedPath, r.URL.Path)
				}

				w.WriteHeader(tt.mockStatusCode)
				if tt.mockResponse != nil {
					json.NewEncoder(w).Encode(tt.mockResponse)
				}
			}))
			defer mockServer.Close()

			// Create test dependencies
			logger := testLogger

			// Create Talaria client
			talariaClient, err := talaria.NewClient(mockServer.URL, "test-auth", logger, testMetrics)
			if err != nil {
				t.Fatalf("Failed to create Talaria client: %v", err)
			}

			// Create device handler
			var trClient *tr1d1um.Client = nil
			var registry *device.Registry = nil
			handler := NewDeviceHandler(talariaClient, trClient, registry, logger, testMetrics)
			req := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/devices/%s/status", tt.deviceID), nil)
			req = req.WithContext(context.WithValue(req.Context(), "deviceID", tt.deviceID))
			w := httptest.NewRecorder()

			// Execute handler
			handler.GetDeviceStatus(w, req)

			// Check status code
			if w.Code != tt.wantStatus {
				t.Errorf("Expected status %d, got %d", tt.wantStatus, w.Code)
			}

			// Check response body
			if tt.checkResponse != nil {
				tt.checkResponse(t, w.Body.String())
			}

			// Verify backend was called
			if callCount == 0 && tt.wantStatus == http.StatusOK {
				t.Error("Expected backend to be called, but it wasn't")
			}
		})
	}
}

// T061: Integration test for 5-second caching behavior
func TestDeviceStatusCaching(t *testing.T) {
	// Create mock Talaria server that counts requests
	callCount := 0
	mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		callCount++
		status := &talaria.DeviceStatsResponse{
			DeviceID: "11:22:33:44:55:66",
			Pending:  0,
			Statistics: talaria.DeviceStatistics{
				BytesSent:        1048576,
				MessagesSent:     100,
				BytesReceived:    2097152,
				MessagesReceived: 150,
				ConnectedAt:      time.Now().Add(-10 * time.Second),
				UpTime:           "24h0m0s",
			},
		}
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(status)
	}))
	defer mockServer.Close()

	// Create test dependencies
	logger := testLogger

	// Create Talaria client
	talariaClient, err := talaria.NewClient(mockServer.URL, "test-auth", logger, testMetrics)
	if err != nil {
		t.Fatalf("Failed to create Talaria client: %v", err)
	}

	// Create device handler
	var trClient *tr1d1um.Client = nil
	var registry *device.Registry = nil
	handler := NewDeviceHandler(talariaClient, trClient, registry, logger, testMetrics)

	deviceID := "112233445566"

	// First request: should call backend (cache miss)
	req1 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/devices/%s/status", deviceID), nil)
	req1 = req1.WithContext(context.WithValue(req1.Context(), "deviceID", deviceID))
	w1 := httptest.NewRecorder()
	handler.GetDeviceStatus(w1, req1)

	if w1.Code != http.StatusOK {
		t.Fatalf("First request failed with status %d", w1.Code)
	}
	if callCount != 1 {
		t.Errorf("Expected 1 backend call after first request, got %d", callCount)
	}

	// Second request (within 5 seconds): should use cache (cache hit)
	time.Sleep(100 * time.Millisecond) // Small delay
	req2 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/devices/%s/status", deviceID), nil)
	req2 = req2.WithContext(context.WithValue(req2.Context(), "deviceID", deviceID))
	w2 := httptest.NewRecorder()
	handler.GetDeviceStatus(w2, req2)

	if w2.Code != http.StatusOK {
		t.Fatalf("Second request failed with status %d", w2.Code)
	}
	if callCount != 1 {
		t.Errorf("Expected 1 backend call after second request (cache hit), got %d", callCount)
	}

	// Third request (after cache expiration): should call backend again (cache miss)
	time.Sleep(6 * time.Second) // Wait for cache to expire
	req3 := httptest.NewRequest(http.MethodGet, fmt.Sprintf("/devices/%s/status", deviceID), nil)
	req3 = req3.WithContext(context.WithValue(req3.Context(), "deviceID", deviceID))
	w3 := httptest.NewRecorder()
	handler.GetDeviceStatus(w3, req3)

	if w3.Code != http.StatusOK {
		t.Fatalf("Third request failed with status %d", w3.Code)
	}
	if callCount != 2 {
		t.Errorf("Expected 2 backend calls after cache expiration, got %d", callCount)
	}
}

// T060: Integration test for circuit breaker scenarios
func TestDeviceStatusCircuitBreaker(t *testing.T) {
	tests := []struct {
		name              string
		failureCount      int
		expectedState     string
		expectedStatus    int
		shouldCallBackend bool
	}{
		{
			name:              "circuit closed - backend healthy",
			failureCount:      0,
			expectedState:     "closed",
			expectedStatus:    http.StatusOK,
			shouldCallBackend: true,
		},
		{
			name:              "circuit opens after failures",
			failureCount:      10,
			expectedState:     "open",
			expectedStatus:    http.StatusServiceUnavailable,
			shouldCallBackend: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			callCount := 0
			mockServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				callCount++
				if tt.failureCount > 0 {
					w.WriteHeader(http.StatusInternalServerError)
					return
				}
				status := &talaria.DeviceStatsResponse{
					DeviceID: "11:22:33:44:55:66",
					Pending:  0,
					Statistics: talaria.DeviceStatistics{
						UpTime:      "24h0m0s",
						ConnectedAt: time.Now(),
					},
				}
				w.WriteHeader(http.StatusOK)
				json.NewEncoder(w).Encode(status)
			}))
			defer mockServer.Close()

			logger := testLogger

			talariaClient, err := talaria.NewClient(mockServer.URL, "test-auth", logger, testMetrics)
			if err != nil {
				t.Fatalf("Failed to create Talaria client: %v", err)
			}

			var trClient *tr1d1um.Client = nil
			var registry *device.Registry = nil
			handler := NewDeviceHandler(talariaClient, trClient, registry, logger, testMetrics)

			// Trigger failures to open circuit breaker
			for i := 0; i < tt.failureCount; i++ {
				req := httptest.NewRequest(http.MethodGet, "/devices/112233445566/status", nil)
				req = req.WithContext(context.WithValue(req.Context(), "deviceID", "112233445566"))
				w := httptest.NewRecorder()
				handler.GetDeviceStatus(w, req)
			}

			// Record call count after failures (before circuit opens or after it opens)
			callCountAfterFailures := callCount

			// Now test the expected behavior
			req := httptest.NewRequest(http.MethodGet, "/devices/112233445566/status", nil)
			req = req.WithContext(context.WithValue(req.Context(), "deviceID", "112233445566"))
			w := httptest.NewRecorder()
			handler.GetDeviceStatus(w, req)

			if w.Code != tt.expectedStatus {
				t.Errorf("Expected status %d, got %d", tt.expectedStatus, w.Code)
			}

			// When circuit is open, backend should not be called for the final test request
			if tt.expectedState == "open" && callCount > callCountAfterFailures {
				t.Errorf("Backend was called when circuit breaker was open")
			}
		})
	}
}
