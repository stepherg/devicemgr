package domain

import (
	"errors"
	"time"
)

// Common domain errors
var (
	ErrDeviceNotFound     = errors.New("device not found")
	ErrServiceUnavailable = errors.New("service unavailable")
	ErrVersionConflict    = errors.New("version conflict")
	ErrInvalidParameter   = errors.New("invalid parameter")
	ErrNotFound           = errors.New("not found")
)

// DeviceConfig is an alias for Configuration (for consistency with tests)
type DeviceConfig = Configuration

// Configuration represents device configuration settings
type Configuration struct {
	// DeviceID is the device this configuration belongs to
	DeviceID string `json:"device_id"`

	// Parameters are the configuration key-value pairs
	// Structure varies by device type
	Parameters map[string]interface{} `json:"parameters"`

	// Version is the configuration version (for optimistic locking)
	Version int64 `json:"version"`

	// UpdatedAt is when configuration was last modified
	UpdatedAt time.Time `json:"updated_at"`

	// UpdatedBy is the user/system that last modified configuration
	UpdatedBy string `json:"updated_by"`

	// Source indicates which backend service stores this config
	// (xconfadmin or tr1d1um)
	Source ConfigSource `json:"source"`
}

// ConfigSource indicates backend service storing configuration
type ConfigSource string

const (
	// ConfigSourceXConfAdmin indicates configuration stored in xconfadmin
	ConfigSourceXConfAdmin ConfigSource = "xconfadmin"
	// ConfigSourceTR1D1UM indicates configuration stored in tr1d1um
	ConfigSourceTR1D1UM ConfigSource = "tr1d1um"
)
