package domain

import "time"

// APIInstance represents a running instance of the API layer
type APIInstance struct {
	// ID is the unique instance identifier
	ID string `json:"id"`

	// HostName is the hostname where instance is running
	HostName string `json:"host_name"`

	// Health is the current health status
	Health InstanceHealth `json:"health"`

	// BackendConnectivity tracks connectivity to backend services
	BackendConnectivity map[string]bool `json:"backend_connectivity"`

	// LastHeartbeat is when instance last published heartbeat
	LastHeartbeat time.Time `json:"last_heartbeat"`

	// StartedAt is when instance started
	StartedAt time.Time `json:"started_at"`
}

// InstanceHealth represents instance health status
type InstanceHealth string

const (
	// InstanceHealthHealthy indicates instance is fully operational
	InstanceHealthHealthy InstanceHealth = "healthy"
	// InstanceHealthDegraded indicates instance has issues but still operational
	InstanceHealthDegraded InstanceHealth = "degraded"
	// InstanceHealthUnhealthy indicates instance is not operational
	InstanceHealthUnhealthy InstanceHealth = "unhealthy"
)

// ClusterState represents shared state across all API instances
type ClusterState struct {
	// Instances is the map of active instance IDs to their state
	Instances map[string]*APIInstance `json:"instances"`

	// TotalInstances is the count of active instances
	TotalInstances int `json:"total_instances"`

	// HealthyInstances is the count of healthy instances
	HealthyInstances int `json:"healthy_instances"`

	// UpdatedAt is when cluster state was last updated
	UpdatedAt time.Time `json:"updated_at"`
}

// HasQuorum checks if cluster has majority quorum (>50% instances)
func (cs *ClusterState) HasQuorum() bool {
	if cs.TotalInstances < 2 {
		// Single instance always has quorum
		return true
	}
	// Need majority of total instances to be healthy
	return cs.HealthyInstances > (cs.TotalInstances / 2)
}
