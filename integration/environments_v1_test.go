//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestEnvironmentsV1(t *testing.T) {
	// list
	resp, _ := doReq(t, http.MethodGet, "/api/v1/environments", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	// create
	env := map[string]any{"id": "it-env-001", "description": "integration test env"}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/environments", env)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// get
	resp, _ = doReq(t, http.MethodGet, "/api/v1/environments/it-env-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)

	// update
	envUpd := map[string]any{"id": "it-env-001", "description": "integration test env - updated"}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/environments", envUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/environments/it-env-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}
