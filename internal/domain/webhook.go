package domain

import "time"

// Webhook represents an event subscription configuration
type Webhook struct {
	// ID is the unique webhook identifier (UUID)
	ID string `json:"id"`

	// Name is a human-readable name for the webhook
	Name string `json:"name"`

	// URL is the callback URL for webhook delivery
	URL string `json:"url"`

	// Events are the event types this webhook subscribes to
	Events []string `json:"events"`

	// Filters optionally filter events by various criteria
	Filters map[string]string `json:"filters,omitempty"`

	// Active indicates if webhook is currently active
	Active bool `json:"active"`

	// CreatedAt is when webhook was created
	CreatedAt time.Time `json:"created_at"`

	// UpdatedAt is when webhook was last modified
	UpdatedAt time.Time `json:"updated_at,omitempty"`

	// CreatedBy is the user/system that created the webhook
	CreatedBy string `json:"created_by,omitempty"`

	// FailureCount tracks consecutive delivery failures
	FailureCount int `json:"failure_count,omitempty"`

	// LastSuccessAt is the timestamp of last successful delivery
	LastSuccessAt *time.Time `json:"last_success_at,omitempty"`

	// LastFailureAt is the timestamp of last failed delivery
	LastFailureAt *time.Time `json:"last_failure_at,omitempty"`
}
