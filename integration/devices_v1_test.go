//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestDevicesV1(t *testing.T) {
	t.Run("list devices", func(t *testing.T) {
		resp, _ := doReq(t, http.MethodGet, "/api/v1/devices", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	})
	t.Run("get device invalid id", func(t *testing.T) {
		resp, _ := doReq(t, http.MethodGet, "/api/v1/devices/not-a-mac", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest)
	})
	t.Run("get device by id", func(t *testing.T) {
		id := RealDeviceID(t)
		if id == "" {
			t.Skip("no real device available from backend")
		}
		resp, _ := doReq(t, http.MethodGet, "/api/v1/devices/"+id, nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	})
	t.Run("device status", func(t *testing.T) {
		id := RealDeviceID(t)
		if id == "" {
			t.Skip("no real device available from backend")
		}
		resp, _ := doReq(t, http.MethodGet, "/api/v1/devices/"+id+"/status", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusNotFound, http.StatusServiceUnavailable)
	})
}
