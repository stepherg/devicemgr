package domain

import "time"

// APIKey represents authentication credential for API consumers
type APIKey struct {
	// ID is the unique key identifier
	ID string `json:"id"`

	// Key is the actual API key value (hashed in storage)
	Key string `json:"key"`

	// Name is a human-readable name for the key
	Name string `json:"name"`

	// CreatedAt is when key was created
	CreatedAt time.Time `json:"created_at"`

	// ExpiresAt is optional expiration time
	ExpiresAt *time.Time `json:"expires_at,omitempty"`

	// Active indicates if key is currently active
	Active bool `json:"active"`
}

// IsValid checks if API key is currently valid
func (k *APIKey) IsValid() bool {
	if !k.Active {
		return false
	}
	if k.ExpiresAt != nil && k.ExpiresAt.Before(time.Now()) {
		return false
	}
	return true
}
