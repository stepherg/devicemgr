package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"sync"
	"testing"
	"time"
)

const defaultBaseURL = "http://localhost:8090"

func baseURL() string {
	if v := os.Getenv("DEVICEMGR_API_URL"); v != "" {
		return v
	}
	if v := os.Getenv("API_BASE_URL"); v != "" { // alternate name accepted
		return v
	}
	return defaultBaseURL
}

func newHTTPClient() *http.Client {
	return &http.Client{Timeout: 15 * time.Second}
}

func doReq(t *testing.T, method, path string, body any) (*http.Response, []byte) {
	t.Helper()
	var rbody io.Reader
	if body != nil {
		b, err := json.Marshal(body)
		if err != nil {
			t.Fatalf("failed to marshal body: %v", err)
		}
		rbody = bytes.NewReader(b)
	}
	req, err := http.NewRequest(method, fmt.Sprintf("%s%s", baseURL(), path), rbody)
	if err != nil {
		t.Fatalf("failed to create request: %v", err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	resp, err := newHTTPClient().Do(req)
	if err != nil {
		t.Fatalf("request failed: %v (method=%s path=%s)", err, method, path)
	}
	defer resp.Body.Close()
	b, _ := io.ReadAll(resp.Body)
	return resp, b
}

// assertStatusOneOf fails if status is not in allowed list
func assertStatusOneOf(t *testing.T, got int, allowed ...int) {
	t.Helper()
	for _, a := range allowed {
		if got == a {
			return
		}
	}
	t.Fatalf("unexpected status: got=%d allowed=%v", got, allowed)
}

// RealDeviceID returns a device ID from the live backend if available.
// It queries GET /api/v1/devices and caches the first device ID found
// for the duration of the test run. Returns "" if none found or the
// list request isn't successful.
var realDeviceIDCache struct {
	once sync.Once
	id   string
}

func RealDeviceID(t *testing.T) string {
	t.Helper()
	realDeviceIDCache.once.Do(func() {
		resp, body := doReq(t, http.MethodGet, "/api/v1/devices", nil)
		if resp.StatusCode != http.StatusOK {
			// Non-200 means we can't rely on the body shape; leave id empty
			return
		}
		// Minimal decode: only need the IDs
		var payload struct {
			Items []struct {
				ID string `json:"id"`
			} `json:"items"`
		}
		if err := json.Unmarshal(body, &payload); err != nil {
			// If decoding fails, keep empty id; individual tests will fall back
			return
		}
		if len(payload.Items) > 0 {
			realDeviceIDCache.id = payload.Items[0].ID
		}
	})
	return realDeviceIDCache.id
}

// FirstIDFromMaybeDoubleEncodedJSONArray tries to extract the first object's "id" field
// from a response body that may be either a proper JSON array or a double-encoded
// JSON string containing an array (e.g., "[{\"id\":\"...\"}]\n"). Returns ""
// if the body cannot be decoded or no id is found.
func FirstIDFromMaybeDoubleEncodedJSONArray(t *testing.T, body []byte) string {
	t.Helper()
	// Try direct array decode
	var arr []struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &arr); err == nil {
		if len(arr) > 0 {
			return arr[0].ID
		}
	} else {
		// Try decode as JSON string then decode that into array
		var s string
		if err2 := json.Unmarshal(body, &s); err2 == nil {
			if err3 := json.Unmarshal([]byte(s), &arr); err3 == nil && len(arr) > 0 {
				return arr[0].ID
			}
		}
	}
	return ""
}

// IDFromMaybeDoubleEncodedJSONObject extracts the "id" from a body that may be either
// a direct JSON object or a double-encoded JSON string containing the object.
// Returns the id (which may be an empty string if present and empty) or "" if decoding fails.
func IDFromMaybeDoubleEncodedJSONObject(t *testing.T, body []byte) string {
	t.Helper()
	var obj struct {
		ID string `json:"id"`
	}
	if err := json.Unmarshal(body, &obj); err == nil {
		return obj.ID
	}
	// Try double-encoded case
	var s string
	if err := json.Unmarshal(body, &s); err == nil {
		if err2 := json.Unmarshal([]byte(s), &obj); err2 == nil {
			return obj.ID
		}
	}
	return ""
}

// IDByNameFromListBody scans a response body that is a JSON array (or a
// double-encoded JSON array) of objects containing at least {"id","name"}
// and returns the ID of the first object whose name equals the provided name.
// Returns "" if not found or body shape is incompatible.
func IDByNameFromListBody(t *testing.T, name string, body []byte) string {
	t.Helper()
	type item struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	var arr []item
	if err := json.Unmarshal(body, &arr); err != nil {
		var s string
		if err2 := json.Unmarshal(body, &s); err2 == nil {
			_ = json.Unmarshal([]byte(s), &arr)
		}
	}
	for _, it := range arr {
		if it.Name == name && it.ID != "" {
			return it.ID
		}
	}
	return ""
}
