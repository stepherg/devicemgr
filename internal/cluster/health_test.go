package cluster

import (
	"context"
	"testing"
	"time"
)

func TestNewHealthMonitor(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	monitor := NewHealthMonitor("test-host", stateManager, nil)
	if monitor == nil {
		t.Error("Expected non-nil health monitor")
	}

	if monitor.GetInstanceID() == "" {
		t.Error("Expected non-empty instance ID")
	}
}

func TestHealthMonitor_StartStop(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	monitor := NewHealthMonitor("test-host", stateManager, nil)
	ctx := context.Background()

	// Start monitoring
	if err := monitor.Start(ctx); err != nil {
		t.Fatalf("Expected no error on start, got %v", err)
	}

	// Wait for heartbeat
	time.Sleep(50 * time.Millisecond)

	// Stop monitoring
	if err := monitor.Stop(ctx); err != nil {
		t.Fatalf("Expected no error on stop, got %v", err)
	}
}

func TestHealthMonitor_Heartbeat(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	monitor := NewHealthMonitor("test-host", stateManager, nil)
	ctx := context.Background()

	// Start monitoring
	if err := monitor.Start(ctx); err != nil {
		t.Fatalf("Expected no error on start, got %v", err)
	}
	defer monitor.Stop(ctx)

	// Wait for at least one heartbeat
	time.Sleep(15 * time.Second)

	// Verify instance is registered
	state, err := stateManager.GetClusterState(ctx)
	if err != nil {
		t.Fatalf("Expected no error getting state, got %v", err)
	}

	instanceID := monitor.GetInstanceID()
	if _, exists := state.Instances[instanceID]; !exists {
		t.Error("Expected instance to be registered")
	}
}
