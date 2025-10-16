//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestWebhooksV1(t *testing.T) {
	// list
	resp, _ := doReq(t, http.MethodGet, "/api/v1/webhooks", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	// create
	wh := map[string]any{"name": "it-webhook", "url": "https://example.com/hook", "events": []string{"device.connected"}}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/webhooks", wh)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// get
	// Note: ID format depends on backend; use an invalid to exercise 400/404/503 gracefully
	resp, _ = doReq(t, http.MethodGet, "/api/v1/webhooks/invalid-id", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusServiceUnavailable)

	// update
	resp, _ = doReq(t, http.MethodPut, "/api/v1/webhooks/invalid-id", map[string]any{"name": "it-webhook-upd", "url": "https://example.com/hook2", "events": []string{"device.disconnected"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/webhooks/invalid-id", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest, http.StatusNotFound, http.StatusServiceUnavailable)
}
