package integration

import (
	"fmt"
	"net/http"
	"testing"
)

func TestDCMFormulasAPI(t *testing.T) {
	// List
	resp, body := doReq(t, http.MethodGet, "/api/v1/dcm/formulas", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)

	formulaName := "it-formula"
	// Resolve ID by name (POST may not return id)
	targetID := IDByNameFromListBody(t, formulaName, body)
	if targetID != "" {
		_, _ = doReq(t, http.MethodDelete, "/api/v1/dcm/formulas/"+targetID, nil)
	}

	// Create
	formula := map[string]any{
		"name":        formulaName,
		"description": "Test formula",
		"priority":    1,
		"percentage":  100,
		"condition": map[string]any{
			"freeArg": map[string]any{
				"type": "STRING",
				"name": "model",
			},
			"operation": "IS",
			"fixedArg": map[string]any{
				"bean": map[string]any{
					"value": map[string]any{
						"java.lang.String": "XB6",
					},
				},
			},
		},
		"compoundParts": []any{},
	}

	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/formulas", formula)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)

	// Get
	// Re-list to resolve the ID since POST may not include it
	_, body = doReq(t, http.MethodGet, "/api/v1/dcm/formulas", nil)
	targetID = IDByNameFromListBody(t, formulaName, body)
	resp, _ = doReq(t, http.MethodGet, "/api/v1/dcm/formulas/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// Update
	formulaUpd := map[string]any{
		"name":        formulaName,
		"description": "Test formula updated",
		"priority":    1,
		"percentage":  100,
		"condition": map[string]any{
			"freeArg": map[string]any{
				"type": "STRING",
				"name": "model",
			},
			"operation": "IS",
			"fixedArg": map[string]any{
				"bean": map[string]any{
					"value": map[string]any{
						"java.lang.String": "XB6",
					},
				},
			},
		},
		"compoundParts": []any{},
	}

	resp, _ = doReq(t, http.MethodPut, "/api/v1/dcm/formulas/"+targetID, formulaUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// Filter
	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/formulas/filter", map[string]any{"name": "it"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Bulk
	/*
		bulk := []map[string]any{formula}
		resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/formulas/bulk", bulk)
		// After aligning error propagation, bulk should not return 500 on per-item validation failures (e.g., duplicate name)
		assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
		resp, _ = doReq(t, http.MethodPut, "/api/v1/dcm/formulas/bulk", bulk)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	*/
	// Delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/dcm/formulas/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}

func TestDCMLogUploadAPI(t *testing.T) {
	// List

	repoitem := map[string]any{"name": "test-repo",
		"description":     "Test of Upload Repository",
		"url":             "http://35.161.239.220/xconf/logupload.php",
		"applicationType": "stb",
		"protocol":        "HTTP",
	}

	resp, _ := doReq(t, http.MethodPost, "/api/v1/dcm/uploadrepositories", repoitem)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Re-list upload repositories to discover the ID
	_, body := doReq(t, http.MethodGet, "/api/v1/dcm/uploadrepositories", nil)
	repoID := IDByNameFromListBody(t, "test-repo", body)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/dcm/logupload", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Create
	item := map[string]any{
		"name":              "it-log",
		"uploadOnReboot":    true,
		"numberOfDays":      1,
		"areSettingsActive": true,
		"schedule": map[string]any{
			"type":              "ActNow",
			"expression":        "2 2 * * *",
			"timeZone":          "UTC",
			"expressionL1":      "",
			"expressionL2":      "",
			"expressionL3":      "",
			"timeWindowMinutes": 2,
		},
		"uploadRepositoryId": repoID,
		"applicationType":    "stb",
	}

	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/logupload", item)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Get
	resp, body = doReq(t, http.MethodGet, "/api/v1/dcm/logupload", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	targetID := IDByNameFromListBody(t, "it-log", body)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/dcm/logupload/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// Update
	itemUpd := map[string]any{
		"name":              "it-log",
		"uploadOnReboot":    true,
		"numberOfDays":      1,
		"areSettingsActive": false,
		"schedule": map[string]any{
			"type":              "ActNow",
			"expression":        "2 2 * * *",
			"timeZone":          "UTC",
			"expressionL1":      "",
			"expressionL2":      "",
			"expressionL3":      "",
			"timeWindowMinutes": 2,
		},
		"uploadRepositoryId": repoID,
		"applicationType":    "stb",
	}

	resp, _ = doReq(t, http.MethodPut, "/api/v1/dcm/logupload/"+targetID, itemUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// Filter
	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/logupload/filter", map[string]any{"name": "it"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/dcm/logupload/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}

func TestDCMUploadRepositoriesAPI(t *testing.T) {
	var body []byte
	// List
	testName := "it-repo"
	resp, body := doReq(t, http.MethodGet, "/api/v1/dcm/uploadrepositories", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Best-effort cleanup to avoid 409 conflicts on create
	if resp.StatusCode == http.StatusOK {
		if existingID := IDByNameFromListBody(t, testName, body); existingID != "" {
			_, _ = doReq(t, http.MethodDelete, "/api/v1/dcm/uploadrepositories/"+existingID, nil)
		}
	}
	// Create
	item := map[string]any{"name": testName,
		"description":     "Test of Upload Repository",
		"url":             "http://35.161.239.220/xconf/logupload.php",
		"applicationType": "stb",
		"protocol":        "HTTP",
	}

	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/uploadrepositories", item)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Re-list upload repositories to discover the ID
	_, body = doReq(t, http.MethodGet, "/api/v1/dcm/uploadrepositories", nil)
	targetID := IDByNameFromListBody(t, testName, body)
	fmt.Printf("Created repo ID: %s\n", targetID)
	// Get
	resp, body = doReq(t, http.MethodGet, "/api/v1/dcm/uploadrepositories", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	targetID = IDByNameFromListBody(t, testName, body)

	resp, _ = doReq(t, http.MethodGet, "/api/v1/dcm/uploadrepositories/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// Update
	itemUpd := map[string]any{"name": testName,
		"description":     "Test of Upload Repository updated",
		"url":             "http://35.161.239.220/xconf/logupload.php",
		"applicationType": "stb",
		"protocol":        "HTTP",
	}

	resp, _ = doReq(t, http.MethodPut, "/api/v1/dcm/uploadrepositories/"+targetID, itemUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound, http.StatusMethodNotAllowed)
	// Filter
	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/uploadrepositories/filter", map[string]any{"name": "it"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/dcm/uploadrepositories/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}

func TestDCMDeviceSettingsAPI(t *testing.T) {
	// List
	resp, _ := doReq(t, http.MethodGet, "/api/v1/dcm/devicesettings", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Create
	item := map[string]any{"name": "it-ds",
		"checkOnReboot":     true,
		"settingsAreActive": true,
		"schedule": map[string]any{
			"type":              "ActNow",
			"expression":        "2 2 * * *",
			"timeZone":          "UTC",
			"timeWindowMinutes": 2,
		},
		"applicationType": "stb",
	}

	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/devicesettings", item)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// Get
	resp, body := doReq(t, http.MethodGet, "/api/v1/dcm/devicesettings", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	targetID := IDByNameFromListBody(t, "it-ds", body)
	resp, _ = doReq(t, http.MethodGet, "/api/v1/dcm/devicesettings/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// Update
	itemUpd := map[string]any{"name": "it-ds",
		"checkOnReboot":     true,
		"settingsAreActive": false,
		"schedule": map[string]any{
			"type":              "ActNow",
			"expression":        "2 2 * * *",
			"timeZone":          "UTC",
			"timeWindowMinutes": 2,
		},
		"applicationType": "stb",
	}

	resp, _ = doReq(t, http.MethodPut, "/api/v1/dcm/devicesettings/"+targetID, itemUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// Filter
	resp, _ = doReq(t, http.MethodPost, "/api/v1/dcm/devicesettings/filter", map[string]any{"name": "it"})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// Delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/dcm/devicesettings/"+targetID, nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}
