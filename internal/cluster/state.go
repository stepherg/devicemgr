// Package cluster provides cluster coordination and state management
package cluster

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/redis/go-redis/v9"
)

// StateManager manages cluster state in Redis
type StateManager struct {
	redis   *redis.Client
	metrics *observability.Metrics
	logger  *slog.Logger
}

// NewStateManager creates a new cluster state manager
func NewStateManager(redisAddr string, metrics *observability.Metrics, logger *slog.Logger) (*StateManager, error) {
	// Create Redis client
	client := redis.NewClient(&redis.Options{
		Addr:         redisAddr,
		Password:     "", // No password by default
		DB:           0,
		DialTimeout:  5 * time.Second,
		ReadTimeout:  3 * time.Second,
		WriteTimeout: 3 * time.Second,
		PoolSize:     10,
		MinIdleConns: 2,
	})

	// Test connection
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("failed to connect to Redis: %w", err)
	}

	if logger != nil {
		logger.Info("connected to Redis", "addr", redisAddr)
	}

	return &StateManager{
		redis:   client,
		metrics: metrics,
		logger:  logger,
	}, nil
}

// GetClusterState retrieves the current cluster state from Redis
func (sm *StateManager) GetClusterState(ctx context.Context) (*domain.ClusterState, error) {
	// Get all instance keys
	keys, err := sm.redis.Keys(ctx, "instance:*").Result()
	if err != nil {
		return nil, fmt.Errorf("failed to get instance keys: %w", err)
	}

	state := &domain.ClusterState{
		Instances:        make(map[string]*domain.APIInstance),
		TotalInstances:   0,
		HealthyInstances: 0,
		UpdatedAt:        time.Now(),
	}

	// Get each instance data
	for _, key := range keys {
		data, err := sm.redis.HGetAll(ctx, key).Result()
		if err != nil {
			if sm.logger != nil {
				sm.logger.Error("failed to get instance data", "key", key, "error", err)
			}
			continue
		}

		// Parse instance data
		instance := &domain.APIInstance{
			ID:                  data["id"],
			HostName:            data["host_name"],
			Health:              domain.InstanceHealth(data["health"]),
			BackendConnectivity: make(map[string]bool),
		}

		// Parse timestamps
		if startedAt, err := time.Parse(time.RFC3339, data["started_at"]); err == nil {
			instance.StartedAt = startedAt
		}
		if lastHeartbeat, err := time.Parse(time.RFC3339, data["last_heartbeat"]); err == nil {
			instance.LastHeartbeat = lastHeartbeat
		}

		state.Instances[instance.ID] = instance
		state.TotalInstances++
		if instance.Health == domain.InstanceHealthHealthy {
			state.HealthyInstances++
		}
	}

	return state, nil
}

// RegisterInstance registers this instance in the cluster
func (sm *StateManager) RegisterInstance(ctx context.Context, instance *domain.APIInstance) error {
	key := fmt.Sprintf("instance:%s", instance.ID)

	// Set instance data with TTL
	pipe := sm.redis.Pipeline()
	pipe.HSet(ctx, key, map[string]interface{}{
		"id":             instance.ID,
		"host_name":      instance.HostName,
		"started_at":     instance.StartedAt.Format(time.RFC3339),
		"last_heartbeat": instance.LastHeartbeat.Format(time.RFC3339),
		"health":         string(instance.Health),
	})
	pipe.Expire(ctx, key, 30*time.Second) // TTL for heartbeat

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to register instance: %w", err)
	}

	if sm.logger != nil {
		sm.logger.Info("registered instance", "id", instance.ID, "host_name", instance.HostName)
	}

	return nil
}

// UpdateInstanceHeartbeat updates the last seen timestamp for an instance
func (sm *StateManager) UpdateInstanceHeartbeat(ctx context.Context, instanceID string) error {
	key := fmt.Sprintf("instance:%s", instanceID)

	// Update last heartbeat and refresh TTL
	pipe := sm.redis.Pipeline()
	pipe.HSet(ctx, key, "last_heartbeat", time.Now().Format(time.RFC3339))
	pipe.Expire(ctx, key, 30*time.Second)

	_, err := pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to update heartbeat: %w", err)
	}

	return nil
}

// RemoveInstance removes an instance from the cluster
func (sm *StateManager) RemoveInstance(ctx context.Context, instanceID string) error {
	key := fmt.Sprintf("instance:%s", instanceID)

	err := sm.redis.Del(ctx, key).Err()
	if err != nil {
		return fmt.Errorf("failed to remove instance: %w", err)
	}

	if sm.logger != nil {
		sm.logger.Info("removed instance", "id", instanceID)
	}

	return nil
}

// Close closes the Redis connection
func (sm *StateManager) Close() error {
	return sm.redis.Close()
}

// RedisClient returns the underlying Redis client for other components
func (sm *StateManager) RedisClient() *redis.Client {
	return sm.redis
}
