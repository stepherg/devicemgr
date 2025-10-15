package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
)

func TestAuth_ValidAPIKey(t *testing.T) {
	// Setup
	expiresAt := time.Now().Add(24 * time.Hour)
	validKey := &domain.APIKey{
		ID:        "test-id",
		Key:       "test-key-123",
		Name:      "Test App",
		CreatedAt: time.Now(),
		ExpiresAt: &expiresAt,
		Active:    true,
	}
	config := &AuthConfig{
		ValidAPIKeys: map[string]*domain.APIKey{
			"test-key-123": validKey,
		},
	}

	handler := Auth(config)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify API key in context
		key := GetAPIKey(r.Context())
		if key == nil {
			t.Error("Expected API key in context")
		}
		if key.Key != "test-key-123" {
			t.Errorf("Expected key test-key-123, got %s", key.Key)
		}
		w.WriteHeader(http.StatusOK)
	}))

	// Test
	req := httptest.NewRequest("GET", "/v1/devices", nil)
	req.Header.Set("X-API-Key", "test-key-123")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	// Assert
	if w.Code != http.StatusOK {
		t.Errorf("Expected status 200, got %d", w.Code)
	}
}

func TestAuth_MissingAPIKey(t *testing.T) {
	config := &AuthConfig{
		ValidAPIKeys: map[string]*domain.APIKey{},
	}

	handler := Auth(config)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called for missing API key")
	}))

	req := httptest.NewRequest("GET", "/v1/devices", nil)
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuth_InvalidAPIKey(t *testing.T) {
	expiresAt := time.Now().Add(24 * time.Hour)
	config := &AuthConfig{
		ValidAPIKeys: map[string]*domain.APIKey{
			"valid-key": {
				ID:        "valid-id",
				Key:       "valid-key",
				Name:      "Valid",
				CreatedAt: time.Now(),
				ExpiresAt: &expiresAt,
				Active:    true,
			},
		},
	}

	handler := Auth(config)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called for invalid API key")
	}))

	req := httptest.NewRequest("GET", "/v1/devices", nil)
	req.Header.Set("X-API-Key", "invalid-key")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuth_ExpiredAPIKey(t *testing.T) {
	expiresAt := time.Now().Add(-24 * time.Hour) // Expired yesterday
	expiredKey := &domain.APIKey{
		ID:        "expired-id",
		Key:       "expired-key",
		Name:      "Expired",
		CreatedAt: time.Now().Add(-48 * time.Hour),
		ExpiresAt: &expiresAt,
		Active:    true, // Active but expired
	}
	config := &AuthConfig{
		ValidAPIKeys: map[string]*domain.APIKey{
			"expired-key": expiredKey,
		},
	}

	handler := Auth(config)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		t.Error("Handler should not be called for expired API key")
	}))

	req := httptest.NewRequest("GET", "/v1/devices", nil)
	req.Header.Set("X-API-Key", "expired-key")
	w := httptest.NewRecorder()

	handler.ServeHTTP(w, req)

	if w.Code != http.StatusUnauthorized {
		t.Errorf("Expected status 401, got %d", w.Code)
	}
}

func TestAuth_HealthEndpointNoAuth(t *testing.T) {
	config := &AuthConfig{
		ValidAPIKeys: map[string]*domain.APIKey{},
	}

	handler := Auth(config)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
	}))

	tests := []struct {
		name string
		path string
	}{
		{"health", "/v1/health"},
		{"ready", "/v1/ready"},
		{"metrics", "/v1/metrics"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", tt.path, nil)
			w := httptest.NewRecorder()

			handler.ServeHTTP(w, req)

			if w.Code != http.StatusOK {
				t.Errorf("Expected status 200 for %s, got %d", tt.path, w.Code)
			}
		})
	}
}

func TestGetAPIKey_NoKey(t *testing.T) {
	req := httptest.NewRequest("GET", "/", nil)
	key := GetAPIKey(req.Context())
	if key != nil {
		t.Error("Expected nil API key from empty context")
	}
}
