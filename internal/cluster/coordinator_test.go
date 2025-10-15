package cluster

import (
	"context"
	"testing"
	"time"
)

func TestNewCoordinator(t *testing.T) {
	// Note: This test requires a real Redis instance
	// Skip if Redis not available
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	coordinator := NewCoordinator(stateManager, nil, nil)
	if coordinator == nil {
		t.Error("Expected non-nil coordinator")
	}
}

func TestCoordinator_GetClusterState(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	coordinator := NewCoordinator(stateManager, nil, nil)
	ctx := context.Background()

	state, err := coordinator.GetClusterState(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if state == nil {
		t.Error("Expected non-nil state")
	}

	if state.TotalInstances < 0 {
		t.Error("Expected non-negative total instances")
	}
}

func TestCoordinator_HasQuorum(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	coordinator := NewCoordinator(stateManager, nil, nil)
	ctx := context.Background()

	hasQuorum, err := coordinator.HasQuorum(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	// With no instances or single instance, should have quorum
	if !hasQuorum {
		t.Error("Expected quorum with single instance")
	}
}

func TestCoordinator_GetHealthyInstances(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	coordinator := NewCoordinator(stateManager, nil, nil)
	ctx := context.Background()

	healthy, err := coordinator.GetHealthyInstances(ctx)
	if err != nil {
		t.Fatalf("Expected no error, got %v", err)
	}

	if healthy == nil {
		t.Error("Expected non-nil healthy instances slice")
	}
}

func TestCoordinator_MonitorCluster(t *testing.T) {
	stateManager, err := NewStateManager("localhost:6379", nil, nil)
	if err != nil {
		t.Skip("Redis not available, skipping test")
	}
	defer stateManager.Close()

	coordinator := NewCoordinator(stateManager, nil, nil)
	ctx, cancel := context.WithTimeout(context.Background(), 100*time.Millisecond)
	defer cancel()

	// Should complete without panic when context is canceled
	coordinator.MonitorCluster(ctx, 10*time.Millisecond)
}
