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
	"github.com/stepherg/devicemgr/internal/domain"
)

// T058: Contract test for GET /devices/{deviceId}
func TestGetDevice(t *testing.T) {
	tests := []struct {
		name           string
		deviceID       string
		mockResponse   *talaria.DeviceInfoResponse
		mockStatusCode int
		wantStatus     int
		wantError      bool
		checkResponse  func(t *testing.T, body string)
	}{
		{
			name:     "valid device with colon-separated MAC",
			deviceID: "11:22:33:44:55:66",
			mockResponse: &talaria.DeviceInfoResponse{
				ID:              "11:22:33:44:55:66",
				Model:           "RDK-X1",
				FirmwareVersion: "1.2.3",
				ConnectionState: "online",
				LastSeen:        time.Now(),
				Capabilities:    []string{"config", "reboot"},
				Tags:            map[string]string{"location": "datacenter-1"},
			},
			mockStatusCode: http.StatusOK,
			wantStatus:     http.StatusOK,
			wantError:      false,
			checkResponse: func(t *testing.T, body string) {
				var device domain.Device
				if err := json.Unmarshal([]byte(body), &device); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if device.ID != "11:22:33:44:55:66" {
					t.Errorf("Expected device ID 11:22:33:44:55:66, got %s", device.ID)
				}
				if device.Model != "RDK-X1" {
					t.Errorf("Expected model RDK-X1, got %s", device.Model)
				}
				if device.ConnectionState != domain.ConnectionStateOnline {
					t.Errorf("Expected connection state online, got %s", device.ConnectionState)
				}
			},
		},
		{
			name:           "device not found",
			deviceID:       "99:99:99:99:99:99",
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
			deviceID:       "11:22:33:44:55:66",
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
				// Verify request path
				expectedPath := fmt.Sprintf("/api/v2/device/%s", tt.deviceID)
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

			// Create Talaria client with mock server URL
			talariaClient, err := talaria.NewClient(mockServer.URL, "test-auth", logger, testMetrics)
			if err != nil {
				t.Fatalf("Failed to create Talaria client: %v", err)
			}

			// Create device handler
			handler := NewDeviceHandler(talariaClient, logger, testMetrics) // Create test request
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
			deviceID: "11:22:33:44:55:66",
			mockResponse: &talaria.DeviceStatsResponse{
				DeviceID:         "11:22:33:44:55:66",
				ConnectionState:  "online",
				UptimeSeconds:    86400,
				BytesSent:        1048576,
				BytesReceived:    2097152,
				MessagesSent:     100,
				MessagesReceived: 150,
				LastPingTime:     time.Now().Add(-10 * time.Second),
				RetrievedAt:      time.Now(),
			},
			mockStatusCode: http.StatusOK,
			wantStatus:     http.StatusOK,
			wantCacheHit:   false,
			checkResponse: func(t *testing.T, body string) {
				var status domain.DeviceStatus
				if err := json.Unmarshal([]byte(body), &status); err != nil {
					t.Fatalf("Failed to unmarshal response: %v", err)
				}
				if status.DeviceID != "11:22:33:44:55:66" {
					t.Errorf("Expected device ID 11:22:33:44:55:66, got %s", status.DeviceID)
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
			deviceID:       "99:99:99:99:99:99",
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
			deviceID:       "11:22:33:44:55:66",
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
				expectedPath := fmt.Sprintf("/api/v2/device/%s/stat", tt.deviceID)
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
			handler := NewDeviceHandler(talariaClient, logger, testMetrics)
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
			DeviceID:         "11:22:33:44:55:66",
			ConnectionState:  "online",
			UptimeSeconds:    86400,
			BytesSent:        1048576,
			BytesReceived:    2097152,
			MessagesSent:     100,
			MessagesReceived: 150,
			LastPingTime:     time.Now().Add(-10 * time.Second),
			RetrievedAt:      time.Now(),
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
	handler := NewDeviceHandler(talariaClient, logger, testMetrics)

	deviceID := "11:22:33:44:55:66"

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
					DeviceID:        "11:22:33:44:55:66",
					ConnectionState: "online",
					UptimeSeconds:   86400,
					RetrievedAt:     time.Now(),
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

			handler := NewDeviceHandler(talariaClient, logger, testMetrics)

			// Trigger failures to open circuit breaker
			for i := 0; i < tt.failureCount; i++ {
				req := httptest.NewRequest(http.MethodGet, "/devices/11:22:33:44:55:66/status", nil)
				req = req.WithContext(context.WithValue(req.Context(), "deviceID", "11:22:33:44:55:66"))
				w := httptest.NewRecorder()
				handler.GetDeviceStatus(w, req)
			}

			// Record call count after failures (before circuit opens or after it opens)
			callCountAfterFailures := callCount

			// Now test the expected behavior
			req := httptest.NewRequest(http.MethodGet, "/devices/11:22:33:44:55:66/status", nil)
			req = req.WithContext(context.WithValue(req.Context(), "deviceID", "11:22:33:44:55:66"))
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
