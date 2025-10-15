package middleware

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	"github.com/stepherg/devicemgr/internal/domain"
)

// AuthConfig holds authentication configuration
type AuthConfig struct {
	// ValidAPIKeys is a map of valid API keys for development
	// In production, this would query Redis or a key management service
	ValidAPIKeys map[string]*domain.APIKey
}

// Auth middleware validates API keys from X-API-Key header
func Auth(config *AuthConfig) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// Skip auth for health/metrics endpoints
			if strings.HasPrefix(r.URL.Path, "/v1/health") ||
				strings.HasPrefix(r.URL.Path, "/v1/ready") ||
				strings.HasPrefix(r.URL.Path, "/v1/metrics") {
				next.ServeHTTP(w, r)
				return
			}

			// Extract API key from header
			apiKey := r.Header.Get("X-API-Key")
			if apiKey == "" {
				slog.Warn("Missing API key", "path", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"Missing X-API-Key header"}`))
				return
			}

			// Validate API key
			key, valid := config.ValidAPIKeys[apiKey]
			if !valid || !key.IsValid() {
				slog.Warn("Invalid API key", "path", r.URL.Path)
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				w.Write([]byte(`{"error":"Invalid API key"}`))
				return
			}

			// Add API key info to context
			ctx := context.WithValue(r.Context(), apiKeyCtxKey, key)
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// GetAPIKey retrieves API key from request context
func GetAPIKey(ctx context.Context) *domain.APIKey {
	if key, ok := ctx.Value(apiKeyCtxKey).(*domain.APIKey); ok {
		return key
	}
	return nil
}

type contextKey string

const apiKeyCtxKey contextKey = "api_key"
