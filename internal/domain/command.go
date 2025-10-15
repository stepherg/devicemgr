package domain

import "time"

// Command represents a request to be executed on a device
type Command struct {
	// ID is the unique command identifier (UUID)
	ID string `json:"id"`

	// DeviceID is the target device
	DeviceID string `json:"device_id"`

	// Type is the command type (e.g., "reboot", "config_change")
	Type string `json:"type"`

	// Parameters are command-specific parameters
	Parameters map[string]interface{} `json:"parameters,omitempty"`

	// Status is the current execution status
	Status CommandStatus `json:"status"`

	// ExecutingInstance is the API instance ID currently executing this command
	// Used for failover tracking
	ExecutingInstance string `json:"executing_instance,omitempty"`

	// Result is the command execution result (if completed)
	Result interface{} `json:"result,omitempty"`

	// Error is the error message (if failed)
	Error string `json:"error,omitempty"`

	// CreatedAt is when command was created
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when command status was last updated
	UpdatedAt time.Time `json:"updated_at"`

	// CompletedAt is when command completed (success or failure)
	CompletedAt *time.Time `json:"completed_at,omitempty"`
}

// CommandStatus represents command execution status
type CommandStatus string

const (
	// CommandStatusPending indicates command is queued
	CommandStatusPending CommandStatus = "pending"
	// CommandStatusExecuting indicates command is being executed
	CommandStatusExecuting CommandStatus = "executing"
	// CommandStatusCompleted indicates command completed successfully
	CommandStatusCompleted CommandStatus = "completed"
	// CommandStatusFailed indicates command execution failed
	CommandStatusFailed CommandStatus = "failed"
)
