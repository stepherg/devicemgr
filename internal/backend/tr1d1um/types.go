// Package tr1d1um provides types and client for interacting with the TR-181 data model via TR1D1UM
package tr1d1um

// SetRequest represents a TR-181 SET command via WRP
type SetRequest struct {
	Command    string                 `json:"command"`    // Always "SET"
	DeviceID   string                 `json:"device_id"`  // MAC address of target device
	Parameters map[string]interface{} `json:"parameters"` // TR-181 parameters to set
}

// GetRequest represents a TR-181 GET command via WRP
type GetRequest struct {
	Command    string   `json:"command"`    // Always "GET"
	DeviceID   string   `json:"device_id"`  // MAC address of target device
	Parameters []string `json:"parameters"` // TR-181 parameter names to retrieve
}

// SetResponse represents the response from a TR-181 SET operation
type SetResponse struct {
	StatusCode int                    `json:"statusCode"` // HTTP-style status code
	Parameters map[string]interface{} `json:"parameters"` // Updated parameters
	Message    string                 `json:"message,omitempty"`
}

// GetResponse represents the response from a TR-181 GET operation
type GetResponse struct {
	StatusCode int                    `json:"statusCode"` // HTTP-style status code
	Parameters map[string]interface{} `json:"parameters"` // Retrieved parameters with values
	Message    string                 `json:"message,omitempty"`
}

// WRPMessage represents a Web Routing Protocol message for TR-181 operations
type WRPMessage struct {
	Type          int    `json:"msg_type"`                   // Message type (3 for SimpleRequestResponse)
	Source        string `json:"source"`                     // Source identifier (devicemgr instance)
	Destination   string `json:"dest"`                       // Destination (device MAC address)
	ContentType   string `json:"content_type"`               // Content type (application/json)
	Payload       []byte `json:"payload"`                    // JSON-encoded request
	TransactionID string `json:"transaction_uuid,omitempty"` // Optional transaction ID
}

// ErrorResponse represents an error response from TR1D1UM
type ErrorResponse struct {
	Error   string `json:"error"`
	Code    int    `json:"code"`
	Message string `json:"message"`
}
