package domain

import "time"

// DeviceStatus represents real-time device operational information
type DeviceStatus struct {
	// DeviceID is the device this status belongs to
	DeviceID string `json:"device_id"`

	// ConnectionState indicates current connection status
	ConnectionState ConnectionState `json:"connection_state"`

	// Uptime is duration device has been running (seconds)
	Uptime int64 `json:"uptime_seconds"`

	// BytesSent is total bytes sent by device
	BytesSent int64 `json:"bytes_sent"`

	// BytesReceived is total bytes received by device
	BytesReceived int64 `json:"bytes_received"`

	// MessagesSent is total WRP messages sent by device
	MessagesSent int64 `json:"messages_sent"`

	// MessagesReceived is total WRP messages received by device
	MessagesReceived int64 `json:"messages_received"`

	// LastPingTime is when device last sent ping/heartbeat
	LastPingTime time.Time `json:"last_ping_time"`

	// RetrievedAt is when this status was retrieved from talaria
	RetrievedAt time.Time `json:"retrieved_at"`
}
