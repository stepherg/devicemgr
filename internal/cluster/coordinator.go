package cluster

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// Coordinator coordinates cluster operations and monitors quorum
type Coordinator struct {
	stateManager *StateManager
	metrics      *observability.Metrics
	logger       *slog.Logger
	mu           sync.RWMutex
	lastState    *domain.ClusterState
}

// NewCoordinator creates a new cluster coordinator
func NewCoordinator(stateManager *StateManager, metrics *observability.Metrics, logger *slog.Logger) *Coordinator {
	return &Coordinator{
		stateManager: stateManager,
		metrics:      metrics,
		logger:       logger,
	}
}

// GetClusterState returns the current cluster state
func (c *Coordinator) GetClusterState(ctx context.Context) (*domain.ClusterState, error) {
	state, err := c.stateManager.GetClusterState(ctx)
	if err != nil {
		return nil, err
	}

	c.mu.Lock()
	c.lastState = state
	c.mu.Unlock()

	// Record metrics
	if c.metrics != nil {
		c.metrics.ClusterInstancesTotal.Set(float64(state.TotalInstances))
		c.metrics.ClusterInstancesHealthy.Set(float64(state.HealthyInstances))

		if state.HasQuorum() {
			c.metrics.ClusterHasQuorum.Set(1)
		} else {
			c.metrics.ClusterHasQuorum.Set(0)
		}
	}

	return state, nil
}

// HasQuorum checks if cluster has majority quorum
func (c *Coordinator) HasQuorum(ctx context.Context) (bool, error) {
	state, err := c.GetClusterState(ctx)
	if err != nil {
		return false, err
	}
	return state.HasQuorum(), nil
}

// GetHealthyInstances returns list of healthy instance IDs
func (c *Coordinator) GetHealthyInstances(ctx context.Context) ([]string, error) {
	state, err := c.GetClusterState(ctx)
	if err != nil {
		return nil, err
	}

	healthy := make([]string, 0, state.HealthyInstances)
	for _, instance := range state.Instances {
		if instance.Health == domain.InstanceHealthHealthy {
			healthy = append(healthy, instance.ID)
		}
	}

	return healthy, nil
}

// MonitorCluster continuously monitors cluster state
func (c *Coordinator) MonitorCluster(ctx context.Context, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ticker.C:
			state, err := c.GetClusterState(ctx)
			if err != nil {
				if c.logger != nil {
					c.logger.Error("failed to get cluster state", "error", err)
				}
				continue
			}

			// Log cluster state
			if c.logger != nil {
				c.logger.Info("cluster state update",
					"total", state.TotalInstances,
					"healthy", state.HealthyInstances,
					"quorum", state.HasQuorum(),
				)
			}

			// Check for quorum loss
			if !state.HasQuorum() && c.logger != nil {
				c.logger.Warn("cluster lost quorum",
					"total", state.TotalInstances,
					"healthy", state.HealthyInstances,
				)
			}

		case <-ctx.Done():
			return
		}
	}
}
