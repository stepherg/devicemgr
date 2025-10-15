// Package xconfadmin provides types and client for interacting with the XConf configuration service
package xconfadmin

// ConfigResponse represents the configuration data retrieved from XConfAdmin
type ConfigResponse struct {
	DeviceID   string                 `json:"deviceId"`
	Version    int64                  `json:"version"` // For optimistic locking
	Parameters map[string]interface{} `json:"parameters"`
	Source     string                 `json:"source"` // "xconfadmin" or "tr1d1um"
	UpdatedAt  int64                  `json:"updatedAt,omitempty"`
}

// ConfigUpdateRequest represents a request to update device configuration
type ConfigUpdateRequest struct {
	DeviceID   string                 `json:"deviceId"`
	Version    int64                  `json:"version"` // Expected current version for optimistic locking
	Parameters map[string]interface{} `json:"parameters"`
}

// ConfigUpdateResponse represents the response from a configuration update operation
type ConfigUpdateResponse struct {
	DeviceID  string `json:"deviceId"`
	Version   int64  `json:"version"` // New version after update
	Success   bool   `json:"success"`
	Message   string `json:"message,omitempty"`
	UpdatedAt int64  `json:"updatedAt,omitempty"`
}

// FirmwareResponse represents firmware version data from XConfAdmin
type FirmwareResponse struct {
	Version      string `json:"version"`
	Model        string `json:"model"`
	DownloadURL  string `json:"download_url"`
	Checksum     string `json:"checksum"`
	Size         int64  `json:"size"`
	ReleaseNotes string `json:"release_notes,omitempty"`
}

// ErrorResponse represents an error response from XConfAdmin
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}
