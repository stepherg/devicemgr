package talaria

import "time"

// DeviceStatsRequest represents a request for device statistics
type DeviceStatsRequest struct {
	// DeviceID is the device MAC address
	DeviceID string `json:"device_id"`
}

// DeviceStatsResponse represents device statistics response from Talaria
// Matches the actual /api/v2/device/{id}/stat response structure
type DeviceStatsResponse struct {
	// DeviceID is the device MAC address
	DeviceID string `json:"id"`

	// Pending is the number of pending messages
	Pending int `json:"pending"`

	// Statistics contains the device statistics
	Statistics DeviceStatistics `json:"statistics"`
}

// DeviceStatistics represents the statistics nested object from Talaria
type DeviceStatistics struct {
	// BytesSent is total bytes sent by device
	BytesSent int64 `json:"bytesSent"`

	// MessagesSent is total WRP messages sent by device
	MessagesSent int64 `json:"messagesSent"`

	// BytesReceived is total bytes received by device
	BytesReceived int64 `json:"bytesReceived"`

	// MessagesReceived is total WRP messages received by device
	MessagesReceived int64 `json:"messagesReceived"`

	// Duplications is the number of duplicate messages
	Duplications int64 `json:"duplications"`

	// ConnectedAt is when the device connected
	ConnectedAt time.Time `json:"connectedAt"`

	// UpTime is the device uptime as a duration string (e.g., "2h12m54s")
	UpTime string `json:"upTime"`
}

// DeviceInfoRequest represents a request for device information
type DeviceInfoRequest struct {
	// DeviceID is the device MAC address
	DeviceID string `json:"device_id"`
}

// DeviceInfoResponse represents device information from Talaria
type DeviceInfoResponse struct {
	// ID is the device MAC address
	ID string `json:"id"`

	// Model is the device model/type
	Model string `json:"model,omitempty"`

	// FirmwareVersion is current firmware version
	FirmwareVersion string `json:"firmware_version,omitempty"`

	// ConnectionState indicates if device is online/offline
	ConnectionState string `json:"state"`

	// LastSeen is when device was last seen online
	LastSeen time.Time `json:"last_seen"`

	// Capabilities lists device capabilities
	Capabilities []string `json:"capabilities,omitempty"`

	// Tags are arbitrary key-value pairs
	Tags map[string]string `json:"tags,omitempty"`
}

// DeviceListResponse represents Talaria's /api/v2/devices response
type DeviceListResponse struct {
	Devices []DeviceListItem `json:"devices"`
}

// DeviceListItem represents a device in Talaria's device list
type DeviceListItem struct {
	ID         string               `json:"id"`
	Pending    int                  `json:"pending"`
	Statistics DeviceListStatistics `json:"statistics"`
}

// DeviceListStatistics represents device statistics from Talaria's device list
type DeviceListStatistics struct {
	BytesSent        int64     `json:"bytesSent"`
	MessagesSent     int64     `json:"messagesSent"`
	BytesReceived    int64     `json:"bytesReceived"`
	MessagesReceived int64     `json:"messagesReceived"`
	ConnectedAt      time.Time `json:"connectedAt"`
	UpTime           string    `json:"upTime"`
}

// WRPMessage represents a Web Routing Protocol message for device communication
type WRPMessage struct {
	// Type is the WRP message type
	Type int `json:"msg_type"`

	// Source is the message source (e.g., "dns:api.example.com/command")
	Source string `json:"source"`

	// Destination is the message destination (e.g., "mac:112233445566/config")
	Destination string `json:"dest"`

	// TransactionUUID is unique transaction identifier
	TransactionUUID string `json:"transaction_uuid"`

	// ContentType is payload content type
	ContentType string `json:"content_type,omitempty"`

	// Payload is the message payload as bytes
	Payload []byte `json:"payload,omitempty"`

	// StatusCode is HTTP-style status code for responses
	StatusCode int `json:"status,omitempty"`

	// Headers are optional HTTP-style headers
	Headers []string `json:"headers,omitempty"`

	// Metadata contains additional metadata
	Metadata map[string]string `json:"metadata,omitempty"`
}
