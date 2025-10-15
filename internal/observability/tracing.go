package observability

import (
	"context"

	"github.com/google/uuid"
)

// GenerateRequestID generates a new unique request ID
func GenerateRequestID() string {
	return uuid.New().String()
}

// WithInstanceID adds instance ID to context
func WithInstanceID(ctx context.Context, instanceID string) context.Context {
	return context.WithValue(ctx, instanceIDKey, instanceID)
}

// GetInstanceID retrieves instance ID from context
func GetInstanceID(ctx context.Context) string {
	if instanceID, ok := ctx.Value(instanceIDKey).(string); ok {
		return instanceID
	}
	return ""
}

const instanceIDKey contextKey = "instance_id"
