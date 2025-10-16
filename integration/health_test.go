//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestHealthEndpoints(t *testing.T) {
	t.Run("health", func(t *testing.T) {
		resp, _ := doReq(t, http.MethodGet, "/api/v1/health", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	})

	t.Run("ready", func(t *testing.T) {
		resp, _ := doReq(t, http.MethodGet, "/api/v1/ready", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	})

	t.Run("metrics", func(t *testing.T) {
		resp, _ := doReq(t, http.MethodGet, "/api/v1/metrics", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK)
	})
}
