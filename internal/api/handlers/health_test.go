package handlers

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// TestHealthEndpoint tests GET /health endpoint
func TestHealthEndpoint(t *testing.T) {
	tests := []struct {
		name           string
		healthStatus   string
		expectedStatus int
		expectedHealth string
	}{
		{
			name:           "healthy instance",
			healthStatus:   "healthy",
			expectedStatus: http.StatusOK,
			expectedHealth: "healthy",
		},
		{
			name:           "degraded instance",
			healthStatus:   "degraded",
			expectedStatus: http.StatusServiceUnavailable,
			expectedHealth: "degraded",
		},
		{
			name:           "unhealthy instance",
			healthStatus:   "unhealthy",
			expectedStatus: http.StatusServiceUnavailable,
			expectedHealth: "unhealthy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock health handler
			handler := NewHealthHandler(testMetrics, testLogger)

			// Wait for initial background health check to complete
			time.Sleep(10 * time.Millisecond)

			handler.SetHealthStatus(tt.healthStatus)

			// Create request
			req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
			rec := httptest.NewRecorder()

			// Call handler
			handler.Health(rec, req)

			// Verify status code
			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// Parse response
			var response HealthResponse
			if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
				t.Fatalf("failed to decode response: %v", err)
			}

			// Verify health status
			if response.Status != tt.expectedHealth {
				t.Errorf("expected health status %q, got %q", tt.expectedHealth, response.Status)
			}

			// Verify instance ID is set
			if response.InstanceID == "" {
				t.Error("instance_id should not be empty")
			}

			// Verify uptime is non-negative
			if response.Uptime < 0 {
				t.Error("uptime should be non-negative")
			}
		})
	}
}

// TestReadyEndpoint tests GET /ready endpoint
func TestReadyEndpoint(t *testing.T) {
	tests := []struct {
		name           string
		backendHealth  map[string]string
		expectedStatus int
		expectReady    bool
	}{
		{
			name: "all backends healthy",
			backendHealth: map[string]string{
				"xconfadmin": "healthy",
				"talaria":    "healthy",
				"tr1d1um":    "healthy",
			},
			expectedStatus: http.StatusOK,
			expectReady:    true,
		},
		{
			name: "one backend unhealthy",
			backendHealth: map[string]string{
				"xconfadmin": "healthy",
				"talaria":    "unhealthy",
				"tr1d1um":    "healthy",
			},
			expectedStatus: http.StatusServiceUnavailable,
			expectReady:    false,
		},
		{
			name: "all backends unhealthy",
			backendHealth: map[string]string{
				"xconfadmin": "unhealthy",
				"talaria":    "unhealthy",
				"tr1d1um":    "unhealthy",
			},
			expectedStatus: http.StatusServiceUnavailable,
			expectReady:    false,
		},
		{
			name: "degraded backends still ready",
			backendHealth: map[string]string{
				"xconfadmin": "degraded",
				"talaria":    "healthy",
				"tr1d1um":    "healthy",
			},
			expectedStatus: http.StatusOK,
			expectReady:    true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock health handler
			handler := NewHealthHandler(testMetrics, testLogger)
			handler.SetBackendHealth(tt.backendHealth)

			// Create request
			req := httptest.NewRequest(http.MethodGet, "/api/v1/ready", nil)
			rec := httptest.NewRecorder()

			// Call handler
			handler.Ready(rec, req)

			// Verify status code
			if rec.Code != tt.expectedStatus {
				t.Errorf("expected status %d, got %d", tt.expectedStatus, rec.Code)
			}

			// If expecting ready, verify response body
			if tt.expectReady {
				var response ReadyResponse
				if err := json.NewDecoder(rec.Body).Decode(&response); err != nil {
					t.Fatalf("failed to decode response: %v", err)
				}

				if response.Ready != true {
					t.Error("expected ready=true")
				}
			}
		})
	}
}

// TestMetricsEndpoint tests GET /metrics endpoint
func TestMetricsEndpoint(t *testing.T) {
	// Create health handler
	handler := NewHealthHandler(testMetrics, testLogger)

	// Create request
	req := httptest.NewRequest(http.MethodGet, "/metrics", nil)
	rec := httptest.NewRecorder()

	// Call handler
	handler.Metrics(rec, req)

	// Verify status code
	if rec.Code != http.StatusOK {
		t.Errorf("expected status 200, got %d", rec.Code)
	}

	// Verify content type (allow for different prometheus versions)
	contentType := rec.Header().Get("Content-Type")
	if !contains(contentType, "text/plain") {
		t.Errorf("unexpected content type: %s", contentType)
	}

	// Verify response contains Prometheus metrics
	body := rec.Body.String()
	if body == "" {
		t.Error("metrics response should not be empty")
	}

	// Just verify we got metrics output (the format may vary)
	if !contains(body, "# HELP") && !contains(body, "# TYPE") {
		t.Error("expected Prometheus formatted metrics in response")
	}
}

// TestBackendHealthCheck tests backend connectivity checking
func TestBackendHealthCheck(t *testing.T) {
	tests := []struct {
		name           string
		backendStatus  int
		expectedHealth string
	}{
		{
			name:           "backend returns 200",
			backendStatus:  http.StatusOK,
			expectedHealth: "healthy",
		},
		{
			name:           "backend returns 500",
			backendStatus:  http.StatusInternalServerError,
			expectedHealth: "unhealthy",
		},
		{
			name:           "backend times out",
			backendStatus:  0, // simulated timeout
			expectedHealth: "unhealthy",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// Create mock backend server
			var backend *httptest.Server
			if tt.backendStatus > 0 {
				backend = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(tt.backendStatus)
				}))
				defer backend.Close()
			}

			// Create health handler
			handler := NewHealthHandler(testMetrics, testLogger)

			// Check backend health
			var health string
			if backend != nil {
				health = handler.CheckBackendHealth(&BackendConfig{URL: backend.URL, HealthURL: backend.URL, HealthPaths: []string{"/"}})
			} else {
				health = handler.CheckBackendHealth(&BackendConfig{URL: "http://invalid:9999", HealthPaths: []string{"/health"}})
			}

			// Verify health status
			if health != tt.expectedHealth {
				t.Errorf("expected health %q, got %q", tt.expectedHealth, health)
			}
		})
	}
}

// Helper function
func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if i+len(substr) <= len(s) && s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Response types for testing
type HealthResponse struct {
	Status        string            `json:"status"`
	InstanceID    string            `json:"instance_id"`
	Uptime        int64             `json:"uptime_seconds"`
	BackendHealth map[string]string `json:"backend_health,omitempty"`
}

type ReadyResponse struct {
	Ready bool `json:"ready"`
}
