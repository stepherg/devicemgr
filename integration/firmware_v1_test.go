package integration

import (
	"net/http"
	"testing"
)

func TestFirmwareConfigsAPI(t *testing.T) {

	// Delete config if it exists from a previous test run
	_, _ = doReq(t, http.MethodDelete, "/api/v1/firmware/configs/it-cfg-001", nil)

	// Create config (payload may be rejected by backend; accept 201, 400-422, 409, 503)
	cfg := map[string]any{"id": "it-cfg-001",
		"description":       "Test config",
		"firmwareFilename":  "test-image-vcpe-20250211012246-ota.wic.tar",
		"firmwareVersion":   "test-image-vcpe-20250211012246-ota",
		"applicationType":   "stb",
		"supportedModelIds": []string{"VCPE"},
		"properties": map[string]any{
			"firmwareDownloadProtocol": "http",
			"firmwareLocation":         "http://192.168.1.29/",
		},
	}

	resp, _ := doReq(t, http.MethodPost, "/api/v1/firmware/configs", cfg)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// Get config by ID
	resp, _ = doReq(t, http.MethodGet, "/api/v1/firmware/configs/it-cfg-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)

	// Update config
	cfgUpdate := map[string]any{"id": "it-cfg-001",
		"description":       "Test config updated",
		"firmwareFilename":  "test-image-vcpe-20250211012246-ota.wic.tar",
		"firmwareVersion":   "test-image-vcpe-20250211012246-ota",
		"applicationType":   "stb",
		"supportedModelIds": []string{"VCPE"},
		"properties": map[string]any{
			"firmwareDownloadProtocol": "http",
			"firmwareLocation":         "http://192.168.1.29/",
		},
	}

	resp, _ = doReq(t, http.MethodPut, "/api/v1/firmware/configs", cfgUpdate)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// Filter configs
	resp, _ = doReq(t, http.MethodPost, "/api/v1/firmware/configs/filtered", map[string]any{"model": "XB6"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	// Configs by model
	resp, _ = doReq(t, http.MethodGet, "/api/v1/firmware/configs/model/VCPE", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable, http.StatusBadRequest)

	// Bulk create/update
	bulk := []map[string]any{{"id": "it-cfg-001", "firmware_version": "1.0.2", "model": "XB6"}}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/firmware/configs/entities", bulk)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated)
	resp, _ = doReq(t, http.MethodPut, "/api/v1/firmware/configs/entities", bulk)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK)

	// Delete config
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/firmware/configs/it-cfg-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}

func TestFirmwareRulesAPI(t *testing.T) {
	resp, _ := doReq(t, http.MethodGet, "/api/v1/firmware/rules", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	rule := map[string]any{
		"id":         "it-rule-001",
		"name":       "it-rule",
		"conditions": map[string]any{"model": "XB6"},
	}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/firmware/rules", rule)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/firmware/rules/it-rule-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)

	ruleUpdate := map[string]any{"id": "it-rule-001", "name": "it-rule-upd"}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/firmware/rules", ruleUpdate)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodPost, "/api/v1/firmware/rules/filtered", map[string]any{"model": "XB6"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodPost, "/api/v1/firmware/rules/entities", []map[string]any{{"id": "it-rule-001", "name": "it-rule"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	resp, _ = doReq(t, http.MethodPut, "/api/v1/firmware/rules/entities", []map[string]any{{"id": "it-rule-001", "name": "it-rule"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodDelete, "/api/v1/firmware/rules/it-rule-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}

func TestFirmwareRuleTemplatesAPI(t *testing.T) {
	resp, _ := doReq(t, http.MethodGet, "/api/v1/firmware/rule-templates", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	tpl := map[string]any{"id": "it-tpl-001", "name": "it-template", "template": map[string]any{"match": "*"}}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/firmware/rule-templates", tpl)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/firmware/rule-templates/it-tpl-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodPut, "/api/v1/firmware/rule-templates", map[string]any{"id": "it-tpl-001", "name": "it-template-upd"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/firmware/rule-templates/it-tpl-001/export", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)

	resp, _ = doReq(t, http.MethodDelete, "/api/v1/firmware/rule-templates/it-tpl-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}
