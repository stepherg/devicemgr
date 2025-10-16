//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestRFCV1(t *testing.T) {
	// Features list
	resp, _ := doReq(t, http.MethodGet, "/api/v1/rfc/features", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Feature create
	feat := map[string]any{"id": "it-rfc-feature-001", "name": "it-feature"}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/features", feat)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Feature get
	resp, _ = doReq(t, http.MethodGet, "/api/v1/rfc/features/it-rfc-feature-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// Feature update
	featUpd := map[string]any{"id": "it-rfc-feature-001", "name": "it-feature-upd"}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/rfc/features/it-rfc-feature-001", featUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// Feature filter
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/features/filter", map[string]any{"name": "it"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Feature bulk
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/features/bulk", []map[string]any{feat})
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodPut, "/api/v1/rfc/features/bulk", []map[string]any{feat})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Feature test/export/import
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/features/test", map[string]any{"featureId": "it-rfc-feature-001"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodGet, "/api/v1/rfc/features/export", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/features/import", []map[string]any{feat})
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Feature delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/rfc/features/it-rfc-feature-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)

	// Rules list
	resp, _ = doReq(t, http.MethodGet, "/api/v1/rfc/rules", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Rule create
	rule := map[string]any{"id": "it-rfc-rule-001", "name": "it-rule"}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/rules", rule)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Rule get
	resp, _ = doReq(t, http.MethodGet, "/api/v1/rfc/rules/it-rfc-rule-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// Rule update
	ruleUpd := map[string]any{"id": "it-rfc-rule-001", "name": "it-rule-upd"}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/rfc/rules/it-rfc-rule-001", ruleUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// Rule filter
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/rules/filter", map[string]any{"name": "it"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Rule bulk
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/rules/bulk", []map[string]any{rule})
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodPut, "/api/v1/rfc/rules/bulk", []map[string]any{rule})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Rule test/export/import
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/rules/test", map[string]any{"ruleId": "it-rfc-rule-001"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodGet, "/api/v1/rfc/rules/export", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodPost, "/api/v1/rfc/rules/import", []map[string]any{rule})
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Rule delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/rfc/rules/it-rfc-rule-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}
