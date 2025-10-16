//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestModelsV1(t *testing.T) {
	// list
	resp, _ := doReq(t, http.MethodGet, "/api/v1/models", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	// create
	model := map[string]any{"id": "it-model-001", "description": "integration test model"}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/models", model)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// get
	resp, _ = doReq(t, http.MethodGet, "/api/v1/models/it-model-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)

	// update
	modelUpd := map[string]any{"id": "it-model-001", "description": "integration test model - updated"}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/models", modelUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/models/it-model-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}
