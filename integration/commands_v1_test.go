//go:build integration
// +build integration

package integration

import (
	"net/http"
	"testing"
)

func TestCommandsV1(t *testing.T) {
	t.Run("list commands for device", func(t *testing.T) {
		id := RealDeviceID(t)
		if id == "" {
			t.Skip("no real device available from backend")
		}
		resp, _ := doReq(t, http.MethodGet, "/api/v1/devices/"+id+"/commands", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusOK, http.StatusServiceUnavailable)
	})

	t.Run("execute command invalid payload", func(t *testing.T) {
		id := RealDeviceID(t)
		if id == "" {
			t.Skip("no real device available from backend")
		}
		resp, _ := doReq(t, http.MethodPost, "/api/v1/devices/"+id+"/commands", map[string]any{"foo": "bar"})
		assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest)
	})

	t.Run("get command invalid id format", func(t *testing.T) {
		resp, _ := doReq(t, http.MethodGet, "/api/v1/commands/not-a-uuid", nil)
		assertStatusOneOf(t, resp.StatusCode, http.StatusBadRequest)
	})
}
