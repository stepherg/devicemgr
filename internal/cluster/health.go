package cluster

import (
	"context"
	"log/slog"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/google/uuid"
)

// HealthMonitor monitors instance health and publishes heartbeats
type HealthMonitor struct {
	instanceID   string
	hostName     string
	stateManager *StateManager
	logger       *slog.Logger
	stopChan     chan struct{}
}

// NewHealthMonitor creates a new health monitor
func NewHealthMonitor(hostName string, stateManager *StateManager, logger *slog.Logger) *HealthMonitor {
	return &HealthMonitor{
		instanceID:   uuid.New().String(),
		hostName:     hostName,
		stateManager: stateManager,
		logger:       logger,
		stopChan:     make(chan struct{}),
	}
}

// Start begins health monitoring and heartbeat publishing
func (hm *HealthMonitor) Start(ctx context.Context) error {
	// Register instance
	instance := &domain.APIInstance{
		ID:                  hm.instanceID,
		HostName:            hm.hostName,
		Health:              domain.InstanceHealthHealthy,
		BackendConnectivity: make(map[string]bool),
		LastHeartbeat:       time.Now(),
		StartedAt:           time.Now(),
	}

	if err := hm.stateManager.RegisterInstance(ctx, instance); err != nil {
		return err
	}

	// Start heartbeat goroutine
	go hm.heartbeatLoop(ctx)

	if hm.logger != nil {
		hm.logger.Info("health monitor started", "instance_id", hm.instanceID, "host_name", hm.hostName)
	}

	return nil
}

// Stop stops the health monitor
func (hm *HealthMonitor) Stop(ctx context.Context) error {
	close(hm.stopChan)

	// Unregister instance
	if err := hm.stateManager.RemoveInstance(ctx, hm.instanceID); err != nil {
		if hm.logger != nil {
			hm.logger.Error("failed to unregister instance", "error", err)
		}
		return err
	}

	if hm.logger != nil {
		hm.logger.Info("health monitor stopped", "instance_id", hm.instanceID)
	}

	return nil
}

// GetInstanceID returns the instance ID
func (hm *HealthMonitor) GetInstanceID() string {
	return hm.instanceID
}

// heartbeatLoop publishes heartbeats every 10 seconds
func (hm *HealthMonitor) heartbeatLoop(ctx context.Context) {
	ticker := time.NewTicker(10 * time.Second)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			if err := hm.stateManager.UpdateInstanceHeartbeat(ctx, hm.instanceID); err != nil {
				if hm.logger != nil {
					hm.logger.Error("failed to update heartbeat", "error", err)
				}
			}
		case <-hm.stopChan:
			return
		case <-ctx.Done():
			return
		}
	}
}
