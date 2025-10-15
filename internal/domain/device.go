// Package domain contains core domain entities for the device management API
package domain

import "time"

// Device represents a managed device in the system
type Device struct {
	// ID is the unique device identifier (typically MAC address)
	ID string `json:"id"`

	// Model is the device model/type (e.g., "RDK-X1", "RDK-V")
	Model string `json:"model"`

	// FirmwareVersion is the current firmware version running on device
	FirmwareVersion string `json:"firmware_version"`

	// ConnectionState indicates if device is online/offline
	ConnectionState ConnectionState `json:"connection_state"`

	// LastSeen is the timestamp when device was last seen online
	LastSeen time.Time `json:"last_seen"`

	// Capabilities lists device capabilities (features supported)
	Capabilities []string `json:"capabilities"`

	// Tags are arbitrary key-value pairs for device classification
	Tags map[string]string `json:"tags,omitempty"`
}

// ConnectionState represents device connection status
type ConnectionState string

const (
	// ConnectionStateOnline indicates device is currently connected
	ConnectionStateOnline ConnectionState = "online"
	// ConnectionStateOffline indicates device is disconnected
	ConnectionStateOffline ConnectionState = "offline"
	// ConnectionStateUnknown indicates connection state is unknown
	ConnectionStateUnknown ConnectionState = "unknown"
)
