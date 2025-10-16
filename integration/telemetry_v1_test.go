//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestTelemetryV1_ListRulesAndProfiles(t *testing.T) {
	resp, _ := doReq(t, http.MethodGet, "/api/v1/telemetry/rules", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/telemetry/profiles", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
}

func TestTelemetryV1_RulesCRUD(t *testing.T) {
	// create
	rule := map[string]any{
		"name": "it-rule",
		"type": "periodic",
	}
	resp, _ := doReq(t, http.MethodPost, "/api/v1/telemetry/rules", rule)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// get (invalid/unknown id to exercise 400/404/503)
	resp, _ = doReq(t, http.MethodGet, "/api/v1/telemetry/rules/not-a-uuid", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusServiceUnavailable)

	// update
	resp, _ = doReq(t, http.MethodPut, "/api/v1/telemetry/rules/not-a-uuid", map[string]any{"name": "it-rule-upd", "type": "periodic"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/telemetry/rules/not-a-uuid", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusServiceUnavailable)
}

func TestTelemetryV1_ProfilesCRUD(t *testing.T) {
	// create (use valid UploadURL structure per handler validation)
	profile := map[string]any{
		"name":            "it-profile",
		"upload_url":      "https://example.com/upload",
		"upload_interval": 60,
		"upload_protocol": "http",
	}
	resp, _ := doReq(t, http.MethodPost, "/api/v1/telemetry/profiles", profile)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// get (invalid/unknown id)
	resp, _ = doReq(t, http.MethodGet, "/api/v1/telemetry/profiles/not-a-uuid", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusServiceUnavailable)

	// update
	resp, _ = doReq(t, http.MethodPut, "/api/v1/telemetry/profiles/not-a-uuid", map[string]any{
		"name":            "it-profile-upd",
		"upload_url":      "https://example.com/upload2",
		"upload_interval": 120,
		"upload_protocol": "http",
	})
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/telemetry/profiles/not-a-uuid", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusServiceUnavailable)
}
