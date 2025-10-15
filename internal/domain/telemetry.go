package domain

import "time"

// TelemetryRule represents a telemetry collection rule configuration
type TelemetryRule struct {
	// ID is the unique rule identifier (UUID)
	ID string `json:"id"`

	// Name is a human-readable name for the rule
	Name string `json:"name"`

	// Description provides details about what this rule does
	Description string `json:"description,omitempty"`

	// Type is the telemetry type (e.g., "log", "metric", "event")
	Type string `json:"type"`

	// Conditions define when this rule should trigger
	Conditions map[string]interface{} `json:"conditions,omitempty"`

	// Schedule defines when to collect telemetry (cron format)
	Schedule string `json:"schedule,omitempty"`

	// ProfileID links this rule to a telemetry profile
	ProfileID string `json:"profile_id,omitempty"`

	// Filters optionally filter which devices this rule applies to
	Filters map[string]string `json:"filters,omitempty"`

	// Active indicates if rule is currently active
	Active bool `json:"active"`

	// Priority determines rule evaluation order (higher = earlier)
	Priority int `json:"priority,omitempty"`

	// CreatedAt is when rule was created
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when rule was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	// CreatedBy is the user/system that created the rule
	CreatedBy string `json:"created_by,omitempty"`
}

// TelemetryProfile represents a collection of telemetry settings
type TelemetryProfile struct {
	// ID is the unique profile identifier (UUID)
	ID string `json:"id"`

	// Name is a human-readable name for the profile
	Name string `json:"name"`

	// Description provides details about this profile
	Description string `json:"description,omitempty"`

	// Enabled indicates if profile is currently enabled
	Enabled bool `json:"enabled"`

	// UploadURL is where telemetry data should be sent
	UploadURL string `json:"upload_url"`

	// UploadInterval is how often to upload data (in seconds)
	UploadInterval int `json:"upload_interval"`

	// UploadProtocol specifies the protocol to use (e.g., "HTTP", "HTTPS", "MQTT")
	UploadProtocol string `json:"upload_protocol"`

	// CompressionType specifies compression algorithm (e.g., "none", "gzip", "zstd")
	CompressionType string `json:"compression_type,omitempty"`

	// MaxBufferSize is the maximum buffer size in bytes before forcing upload
	MaxBufferSize int `json:"max_buffer_size,omitempty"`

	// RetryPolicy defines retry behavior on upload failures
	RetryPolicy *RetryPolicy `json:"retry_policy,omitempty"`

	// Tags are arbitrary key-value pairs for categorization
	Tags map[string]string `json:"tags,omitempty"`

	// DeviceFilters specify which devices use this profile
	DeviceFilters map[string]string `json:"device_filters,omitempty"`

	// CreatedAt is when profile was created
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when profile was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	// CreatedBy is the user/system that created the profile
	CreatedBy string `json:"created_by,omitempty"`
}

// RetryPolicy defines retry behavior for telemetry uploads
type RetryPolicy struct {
	// MaxRetries is the maximum number of retry attempts
	MaxRetries int `json:"max_retries"`

	// InitialInterval is the initial retry interval in seconds
	InitialInterval int `json:"initial_interval"`

	// MaxInterval is the maximum retry interval in seconds
	MaxInterval int `json:"max_interval"`

	// Multiplier is the backoff multiplier for exponential backoff
	Multiplier float64 `json:"multiplier"`
}
