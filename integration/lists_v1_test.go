//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestListsV1(t *testing.T) {
	// MAC lists - list
	resp, _ := doReq(t, http.MethodGet, "/api/v1/lists/mac", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// MAC - create
	mac := map[string]any{"id": "it-maclist-001", "entries": []string{"001122334455"}}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/lists/mac", mac)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// MAC - get
	resp, _ = doReq(t, http.MethodGet, "/api/v1/lists/mac/it-maclist-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// MAC - update
	macUpd := map[string]any{"id": "it-maclist-001", "entries": []string{"001122334455", "aabbccddeeff"}}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/lists/mac", macUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// MAC - add/remove entries
	resp, _ = doReq(t, http.MethodPost, "/api/v1/lists/mac/it-maclist-001/add", map[string]any{"entries": []string{"112233445566"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	resp, _ = doReq(t, http.MethodPost, "/api/v1/lists/mac/it-maclist-001/remove", map[string]any{"entries": []string{"112233445566"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// MAC - delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/lists/mac/it-maclist-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)

	// IP groups - list
	resp, _ = doReq(t, http.MethodGet, "/api/v1/lists/ip", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	// IP - create
	ipg := map[string]any{"id": "it-ipg-001", "entries": []string{"192.168.0.1"}}
	resp, _ = doReq(t, http.MethodPost, "/api/v1/lists/ip", ipg)
	assertStatusOneOf(t, resp.StatusCode, http.StatusCreated, http.StatusBadRequest, http.StatusConflict, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// IP - get
	resp, _ = doReq(t, http.MethodGet, "/api/v1/lists/ip/it-ipg-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	// IP - update
	ipgUpd := map[string]any{"id": "it-ipg-001", "entries": []string{"192.168.0.1", "10.0.0.1"}}
	resp, _ = doReq(t, http.MethodPut, "/api/v1/lists/ip", ipgUpd)
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable)
	// IP - add/remove entries
	resp, _ = doReq(t, http.MethodPost, "/api/v1/lists/ip/it-ipg-001/add", map[string]any{"entries": []string{"172.16.0.1"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	resp, _ = doReq(t, http.MethodPost, "/api/v1/lists/ip/it-ipg-001/remove", map[string]any{"entries": []string{"172.16.0.1"}})
	assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusBadRequest, http.StatusUnprocessableEntity, http.StatusServiceUnavailable, http.StatusNotFound)
	// IP - delete
	resp, _ = doReq(t, http.MethodDelete, "/api/v1/lists/ip/it-ipg-001", nil)
	assertStatusOneOf(t, resp.StatusCode, http.StatusNoContent, http.StatusNotFound, http.StatusServiceUnavailable)
}
