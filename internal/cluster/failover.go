package cluster

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/google/uuid"
)

// FailoverHandler tracks in-flight requests and handles failover
type FailoverHandler struct {
	coordinator *Coordinator
	logger      *slog.Logger
	mu          sync.RWMutex
	inFlight    map[string]*RequestTracker
}

// RequestTracker tracks an in-flight request
type RequestTracker struct {
	RequestID  string
	DeviceID   string
	InstanceID string
	StartedAt  time.Time
	Operation  string
	CanRetry   bool
	RetryCount int
	MaxRetries int
}

// NewFailoverHandler creates a new failover handler
func NewFailoverHandler(coordinator *Coordinator, logger *slog.Logger) *FailoverHandler {
	return &FailoverHandler{
		coordinator: coordinator,
		logger:      logger,
		inFlight:    make(map[string]*RequestTracker),
	}
}

// TrackRequest starts tracking a request
func (fh *FailoverHandler) TrackRequest(ctx context.Context, deviceID, instanceID, operation string, canRetry bool) *RequestTracker {
	tracker := &RequestTracker{
		RequestID:  uuid.New().String(),
		DeviceID:   deviceID,
		InstanceID: instanceID,
		StartedAt:  time.Now(),
		Operation:  operation,
		CanRetry:   canRetry,
		RetryCount: 0,
		MaxRetries: 3,
	}

	fh.mu.Lock()
	fh.inFlight[tracker.RequestID] = tracker
	fh.mu.Unlock()

	if fh.logger != nil {
		fh.logger.Debug("tracking request",
			"request_id", tracker.RequestID,
			"device_id", deviceID,
			"instance_id", instanceID,
			"operation", operation,
		)
	}

	return tracker
}

// CompleteRequest marks a request as completed
func (fh *FailoverHandler) CompleteRequest(requestID string) {
	fh.mu.Lock()
	delete(fh.inFlight, requestID)
	fh.mu.Unlock()

	if fh.logger != nil {
		fh.logger.Debug("completed request", "request_id", requestID)
	}
}

// GetInFlightCount returns number of in-flight requests
func (fh *FailoverHandler) GetInFlightCount() int {
	fh.mu.RLock()
	defer fh.mu.RUnlock()
	return len(fh.inFlight)
}

// GetInFlightRequests returns list of in-flight requests
func (fh *FailoverHandler) GetInFlightRequests() []*RequestTracker {
	fh.mu.RLock()
	defer fh.mu.RUnlock()

	requests := make([]*RequestTracker, 0, len(fh.inFlight))
	for _, tracker := range fh.inFlight {
		requests = append(requests, tracker)
	}
	return requests
}

// DetectFailure checks if an instance has failed
func (fh *FailoverHandler) DetectFailure(ctx context.Context, instanceID string) (bool, error) {
	state, err := fh.coordinator.GetClusterState(ctx)
	if err != nil {
		return false, err
	}

	// Check if instance still exists
	instance, exists := state.Instances[instanceID]
	if !exists {
		return true, nil // Instance disappeared
	}

	// Check if instance is unhealthy
	if instance.Health == "unhealthy" {
		return true, nil
	}

	// Check if heartbeat is stale (> 30 seconds old)
	if time.Since(instance.LastHeartbeat) > 30*time.Second {
		return true, nil
	}

	return false, nil
}

// RetryFailedRequests attempts to retry requests from failed instance
func (fh *FailoverHandler) RetryFailedRequests(ctx context.Context, failedInstanceID string) []string {
	fh.mu.Lock()
	defer fh.mu.Unlock()

	retriedRequests := make([]string, 0)

	for requestID, tracker := range fh.inFlight {
		if tracker.InstanceID != failedInstanceID {
			continue
		}

		if !tracker.CanRetry {
			if fh.logger != nil {
				fh.logger.Warn("cannot retry request",
					"request_id", requestID,
					"device_id", tracker.DeviceID,
					"operation", tracker.Operation,
				)
			}
			continue
		}

		if tracker.RetryCount >= tracker.MaxRetries {
			if fh.logger != nil {
				fh.logger.Error("max retries exceeded",
					"request_id", requestID,
					"device_id", tracker.DeviceID,
					"operation", tracker.Operation,
					"retry_count", tracker.RetryCount,
				)
			}
			continue
		}

		// Mark for retry
		tracker.RetryCount++
		retriedRequests = append(retriedRequests, requestID)

		if fh.logger != nil {
			fh.logger.Info("retrying request",
				"request_id", requestID,
				"device_id", tracker.DeviceID,
				"operation", tracker.Operation,
				"retry_count", tracker.RetryCount,
			)
		}
	}

	return retriedRequests
}

// CleanupStaleRequests removes requests older than timeout
func (fh *FailoverHandler) CleanupStaleRequests(timeout time.Duration) []string {
	fh.mu.Lock()
	defer fh.mu.Unlock()

	staleRequests := make([]string, 0)
	now := time.Now()

	for requestID, tracker := range fh.inFlight {
		if now.Sub(tracker.StartedAt) > timeout {
			staleRequests = append(staleRequests, requestID)
			delete(fh.inFlight, requestID)

			if fh.logger != nil {
				fh.logger.Warn("removed stale request",
					"request_id", requestID,
					"device_id", tracker.DeviceID,
					"operation", tracker.Operation,
					"age", now.Sub(tracker.StartedAt),
				)
			}
		}
	}

	return staleRequests
}
