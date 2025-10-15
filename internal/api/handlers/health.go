package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"os"
	"sync"
	"time"

	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/google/uuid"
	"github.com/prometheus/client_golang/prometheus/promhttp"
)

// getEnvOrDefault returns environment variable value or default if not set
func getEnvOrDefault(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// BackendConfig holds backend service configuration
type BackendConfig struct {
	URL         string
	HealthURL   string
	HealthPaths []string // Try these paths in order
}

// HealthHandler handles health check endpoints
type HealthHandler struct {
	metrics       *observability.Metrics
	logger        *slog.Logger
	instanceID    string
	startTime     time.Time
	mu            sync.RWMutex
	healthStatus  string
	backendHealth map[string]string
	backends      map[string]*BackendConfig
}

// NewHealthHandler creates a new health handler
func NewHealthHandler(metrics *observability.Metrics, logger *slog.Logger) *HealthHandler {
	hostname, _ := os.Hostname()

	h := &HealthHandler{
		metrics:       metrics,
		logger:        logger,
		instanceID:    uuid.New().String(),
		startTime:     time.Now(),
		healthStatus:  "healthy",
		backendHealth: make(map[string]string),
		backends: map[string]*BackendConfig{
			"xconfadmin": {
				URL:         os.Getenv("XCONFADMIN_URL"),
				HealthURL:   getEnvOrDefault("XCONFADMIN_HEALTH_URL", ""),
				HealthPaths: []string{"/metrics"}, // XConfAdmin has /metrics endpoint
			},
			"talaria": {
				URL:         os.Getenv("TALARIA_URL"),
				HealthURL:   getEnvOrDefault("TALARIA_HEALTH_URL", "http://localhost:6201"),
				HealthPaths: []string{"/health"}, // Talaria has dedicated health endpoint on port 6201
			},
			"tr1d1um": {
				URL:         os.Getenv("TR1D1UM_URL"),
				HealthURL:   getEnvOrDefault("TR1D1UM_HEALTH_URL", "http://localhost:6102"),
				HealthPaths: []string{"/health"}, // TR1D1UM has dedicated health endpoint on port 6102
			},
		},
	}

	// Start background health checking
	go h.monitorBackendHealth(context.Background())

	if logger != nil {
		logger.Info("health handler initialized",
			"instance_id", h.instanceID,
			"hostname", hostname,
		)
	}

	return h
}

// Health handles GET /health endpoint
func (h *HealthHandler) Health(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	status := h.healthStatus
	backendHealth := make(map[string]string)
	for k, v := range h.backendHealth {
		backendHealth[k] = v
	}
	h.mu.RUnlock()

	uptime := int64(time.Since(h.startTime).Seconds())

	response := map[string]interface{}{
		"status":         status,
		"instance_id":    h.instanceID,
		"uptime_seconds": uptime,
		"backend_health": backendHealth,
	}

	// Return 503 if degraded or unhealthy
	statusCode := http.StatusOK
	if status == "degraded" || status == "unhealthy" {
		statusCode = http.StatusServiceUnavailable
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)

	if h.logger != nil {
		h.logger.Debug("health check",
			"status", status,
			"uptime", uptime,
		)
	}
}

// Ready handles GET /ready endpoint
func (h *HealthHandler) Ready(w http.ResponseWriter, r *http.Request) {
	h.mu.RLock()
	backendHealth := make(map[string]string)
	for k, v := range h.backendHealth {
		backendHealth[k] = v
	}
	h.mu.RUnlock()

	// Instance is ready if all backends are healthy or degraded (not unhealthy)
	ready := true
	for _, health := range backendHealth {
		if health == "unhealthy" {
			ready = false
			break
		}
	}

	statusCode := http.StatusOK
	if !ready {
		statusCode = http.StatusServiceUnavailable
	}

	response := map[string]interface{}{
		"ready":          ready,
		"backend_health": backendHealth,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(response)

	if h.logger != nil {
		h.logger.Debug("readiness check",
			"ready", ready,
			"backends", backendHealth,
		)
	}
}

// Metrics handles GET /metrics endpoint
func (h *HealthHandler) Metrics(w http.ResponseWriter, r *http.Request) {
	// Delegate to Prometheus handler
	promhttp.Handler().ServeHTTP(w, r)
}

// SetHealthStatus sets the health status (for testing)
func (h *HealthHandler) SetHealthStatus(status string) {
	h.mu.Lock()
	h.healthStatus = status
	h.mu.Unlock()
}

// SetBackendHealth sets backend health (for testing)
func (h *HealthHandler) SetBackendHealth(health map[string]string) {
	h.mu.Lock()
	h.backendHealth = health
	h.mu.Unlock()
}

// CheckBackendHealth checks a single backend's health
// Tries multiple health check paths and returns status
func (h *HealthHandler) CheckBackendHealth(config *BackendConfig) string {
	if config == nil || config.URL == "" {
		return "unhealthy"
	}

	// Use explicit health URL if configured, otherwise try the service URL
	baseURL := config.HealthURL
	if baseURL == "" {
		baseURL = config.URL
	}

	// Try each health path until one succeeds
	lastStatusCode := 0
	for _, path := range config.HealthPaths {
		healthURL := baseURL + path

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		defer cancel()

		req, err := http.NewRequestWithContext(ctx, http.MethodGet, healthURL, nil)
		if err != nil {
			continue
		}

		client := &http.Client{
			Timeout: 3 * time.Second,
		}

		resp, err := client.Do(req)
		if err != nil {
			continue
		}
		resp.Body.Close()
		lastStatusCode = resp.StatusCode

		// Accept 200 or any 2xx status as healthy
		if resp.StatusCode >= 200 && resp.StatusCode < 300 {
			if h.logger != nil {
				h.logger.Debug("backend health check success",
					"url", healthURL,
					"status", resp.StatusCode,
				)
			}
			return "healthy"
		}

		// If we get a 404, it means the server is responding but doesn't have this endpoint
		// This is better than no response at all - mark as degraded
		if resp.StatusCode == 404 {
			if h.logger != nil {
				h.logger.Debug("backend responding but no health endpoint",
					"url", healthURL,
					"status", resp.StatusCode,
				)
			}
			// Continue trying other paths, but remember we got a response
			continue
		}
	}

	// If we got a 404 response, the server is alive but has no health endpoint
	// Consider this "degraded" rather than "unhealthy"
	if lastStatusCode == 404 {
		return "degraded"
	}

	return "unhealthy"
}

// monitorBackendHealth runs background health checks every 5 seconds
func (h *HealthHandler) monitorBackendHealth(ctx context.Context) {
	ticker := time.NewTicker(5 * time.Second)
	defer ticker.Stop()

	// Initial health check
	h.performHealthCheck()

	for {
		select {
		case <-ticker.C:
			h.performHealthCheck()
		case <-ctx.Done():
			return
		}
	}
}

// performHealthCheck checks all backend services
func (h *HealthHandler) performHealthCheck() {
	h.mu.Lock()
	defer h.mu.Unlock()

	healthyCount := 0
	totalCount := 0

	for name, config := range h.backends {
		if config == nil || config.URL == "" {
			continue
		}

		totalCount++
		health := h.CheckBackendHealth(config)
		h.backendHealth[name] = health

		if health == "healthy" || health == "degraded" {
			healthyCount++
		}

		if h.logger != nil {
			healthURL := config.HealthURL
			if healthURL == "" {
				healthURL = config.URL
			}
			h.logger.Debug("backend health check",
				"backend", name,
				"health", health,
				"url", healthURL,
			)
		}
	}

	// Update overall health status based on backend health
	if totalCount == 0 {
		h.healthStatus = "healthy" // No backends configured
	} else if healthyCount == totalCount {
		h.healthStatus = "healthy" // All backends healthy
	} else if healthyCount > 0 {
		h.healthStatus = "degraded" // Some backends unhealthy
	} else {
		h.healthStatus = "unhealthy" // All backends unhealthy
	}

	if h.logger != nil {
		h.logger.Info("health check completed",
			"status", h.healthStatus,
			"healthy_backends", healthyCount,
			"total_backends", totalCount,
		)
	}
}
