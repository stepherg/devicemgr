// Package device provides device registry and tracking functionality
package device

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"sort"
	"strings"
	"time"

	"github.com/redis/go-redis/v9"
)

const (
	// Redis key prefixes
	deviceKeyPrefix     = "device:"
	deviceIndexKey      = "devices:index"
	deviceModelIndexKey = "devices:model:"
	deviceStateIndexKey = "devices:state:"

	// Default TTL for device entries (7 days)
	defaultDeviceTTL = 7 * 24 * time.Hour
)

// Device represents a device in the registry
type Device struct {
	ID              string            `json:"id"`
	Model           string            `json:"model"`
	FirmwareVersion string            `json:"firmware_version"`
	ConnectionState string            `json:"connection_state"`
	LastSeen        time.Time         `json:"last_seen"`
	FirstSeen       time.Time         `json:"first_seen"`
	Capabilities    []string          `json:"capabilities,omitempty"`
	Tags            map[string]string `json:"tags,omitempty"`
	UpdatedAt       time.Time         `json:"updated_at"`
}

// ListOptions defines options for listing devices
type ListOptions struct {
	Limit           int
	Offset          int
	Model           string
	ConnectionState string
	Sort            string // e.g., "last_seen:desc", "id:asc"
	Search          string
}

// DeviceList represents a paginated list of devices
type DeviceList struct {
	Items   []Device `json:"items"`
	Total   int      `json:"total"`
	Limit   int      `json:"limit"`
	Offset  int      `json:"offset"`
	HasMore bool     `json:"has_more"`
}

// Registry manages device tracking and discovery
type Registry struct {
	redis  *redis.Client
	logger *slog.Logger
}

// NewRegistry creates a new device registry
func NewRegistry(redisClient *redis.Client, logger *slog.Logger) *Registry {
	return &Registry{
		redis:  redisClient,
		logger: logger,
	}
}

// Register adds or updates a device in the registry
func (r *Registry) Register(ctx context.Context, device *Device) error {
	now := time.Now()
	device.UpdatedAt = now

	// If first seen is zero, set it to now
	if device.FirstSeen.IsZero() {
		device.FirstSeen = now
	}

	// If last seen is zero, set it to now
	if device.LastSeen.IsZero() {
		device.LastSeen = now
	}

	// Serialize device
	data, err := json.Marshal(device)
	if err != nil {
		return fmt.Errorf("failed to marshal device: %w", err)
	}

	deviceKey := deviceKeyPrefix + device.ID

	// Use pipeline for atomic operations
	pipe := r.redis.Pipeline()

	// Store device data
	pipe.Set(ctx, deviceKey, data, defaultDeviceTTL)

	// Add to global device index
	pipe.ZAdd(ctx, deviceIndexKey, redis.Z{
		Score:  float64(device.LastSeen.Unix()),
		Member: device.ID,
	})

	// Add to model index if model is specified
	if device.Model != "" {
		modelKey := deviceModelIndexKey + device.Model
		pipe.ZAdd(ctx, modelKey, redis.Z{
			Score:  float64(device.LastSeen.Unix()),
			Member: device.ID,
		})
		pipe.Expire(ctx, modelKey, defaultDeviceTTL)
	}

	// Add to state index if state is specified
	if device.ConnectionState != "" {
		stateKey := deviceStateIndexKey + device.ConnectionState
		pipe.ZAdd(ctx, stateKey, redis.Z{
			Score:  float64(device.LastSeen.Unix()),
			Member: device.ID,
		})
		pipe.Expire(ctx, stateKey, defaultDeviceTTL)
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to register device: %w", err)
	}

	r.logger.Debug("device registered",
		"device_id", device.ID,
		"model", device.Model,
		"state", device.ConnectionState,
	)

	return nil
}

// Get retrieves a device by ID
func (r *Registry) Get(ctx context.Context, deviceID string) (*Device, error) {
	deviceKey := deviceKeyPrefix + deviceID

	data, err := r.redis.Get(ctx, deviceKey).Result()
	if err == redis.Nil {
		return nil, fmt.Errorf("device not found: %s", deviceID)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get device: %w", err)
	}

	var device Device
	if err := json.Unmarshal([]byte(data), &device); err != nil {
		return nil, fmt.Errorf("failed to unmarshal device: %w", err)
	}

	return &device, nil
}

// List retrieves devices with pagination and filtering
func (r *Registry) List(ctx context.Context, opts ListOptions) (*DeviceList, error) {
	// Set defaults
	if opts.Limit <= 0 {
		opts.Limit = 50
	}
	if opts.Limit > 500 {
		opts.Limit = 500
	}
	if opts.Sort == "" {
		opts.Sort = "last_seen:desc"
	}

	// Determine which index to use based on filters
	indexKey := deviceIndexKey
	if opts.Model != "" {
		indexKey = deviceModelIndexKey + opts.Model
	} else if opts.ConnectionState != "" {
		indexKey = deviceStateIndexKey + opts.ConnectionState
	}

	// Parse sort
	sortParts := strings.Split(opts.Sort, ":")
	sortField := "last_seen"
	sortOrder := "desc"
	if len(sortParts) == 2 {
		sortField = sortParts[0]
		sortOrder = sortParts[1]
	}

	// Get device IDs from sorted set
	var deviceIDs []string
	var err error

	if sortOrder == "desc" {
		deviceIDs, err = r.redis.ZRevRange(ctx, indexKey, 0, -1).Result()
	} else {
		deviceIDs, err = r.redis.ZRange(ctx, indexKey, 0, -1).Result()
	}

	if err != nil && err != redis.Nil {
		return nil, fmt.Errorf("failed to get device IDs: %w", err)
	}

	total := len(deviceIDs)

	// Apply search filter if specified
	if opts.Search != "" {
		deviceIDs = r.filterBySearch(ctx, deviceIDs, opts.Search)
		total = len(deviceIDs)
	}

	// Apply pagination
	start := opts.Offset
	end := opts.Offset + opts.Limit

	if start >= len(deviceIDs) {
		return &DeviceList{
			Items:   []Device{},
			Total:   total,
			Limit:   opts.Limit,
			Offset:  opts.Offset,
			HasMore: false,
		}, nil
	}

	if end > len(deviceIDs) {
		end = len(deviceIDs)
	}

	paginatedIDs := deviceIDs[start:end]

	// Fetch device details
	devices := make([]Device, 0, len(paginatedIDs))
	for _, deviceID := range paginatedIDs {
		device, err := r.Get(ctx, deviceID)
		if err != nil {
			r.logger.Warn("failed to get device details",
				"device_id", deviceID,
				"error", err,
			)
			continue
		}
		devices = append(devices, *device)
	}

	// Apply additional sorting if not by last_seen
	if sortField != "last_seen" {
		r.sortDevices(devices, sortField, sortOrder)
	}

	hasMore := end < len(deviceIDs)

	return &DeviceList{
		Items:   devices,
		Total:   total,
		Limit:   opts.Limit,
		Offset:  opts.Offset,
		HasMore: hasMore,
	}, nil
}

// filterBySearch filters device IDs by search term
func (r *Registry) filterBySearch(ctx context.Context, deviceIDs []string, search string) []string {
	search = strings.ToLower(search)
	filtered := make([]string, 0)

	for _, deviceID := range deviceIDs {
		// Check if device ID contains search term
		if strings.Contains(strings.ToLower(deviceID), search) {
			filtered = append(filtered, deviceID)
			continue
		}

		// Get device and check model and tags
		device, err := r.Get(ctx, deviceID)
		if err != nil {
			continue
		}

		if strings.Contains(strings.ToLower(device.Model), search) {
			filtered = append(filtered, deviceID)
			continue
		}

		// Search in tags
		for key, value := range device.Tags {
			if strings.Contains(strings.ToLower(key), search) ||
				strings.Contains(strings.ToLower(value), search) {
				filtered = append(filtered, deviceID)
				break
			}
		}
	}

	return filtered
}

// sortDevices sorts devices by field and order
func (r *Registry) sortDevices(devices []Device, field, order string) {
	sort.Slice(devices, func(i, j int) bool {
		var less bool

		switch field {
		case "id":
			less = devices[i].ID < devices[j].ID
		case "model":
			less = devices[i].Model < devices[j].Model
		case "firmware_version":
			less = devices[i].FirmwareVersion < devices[j].FirmwareVersion
		case "connection_state":
			less = devices[i].ConnectionState < devices[j].ConnectionState
		case "last_seen":
			less = devices[i].LastSeen.Before(devices[j].LastSeen)
		case "first_seen":
			less = devices[i].FirstSeen.Before(devices[j].FirstSeen)
		default:
			less = devices[i].LastSeen.Before(devices[j].LastSeen)
		}

		if order == "desc" {
			return !less
		}
		return less
	})
}

// Delete removes a device from the registry
func (r *Registry) Delete(ctx context.Context, deviceID string) error {
	// Get device first to clean up indexes
	device, err := r.Get(ctx, deviceID)
	if err != nil {
		return err
	}

	pipe := r.redis.Pipeline()

	// Delete device data
	pipe.Del(ctx, deviceKeyPrefix+deviceID)

	// Remove from indexes
	pipe.ZRem(ctx, deviceIndexKey, deviceID)

	if device.Model != "" {
		pipe.ZRem(ctx, deviceModelIndexKey+device.Model, deviceID)
	}

	if device.ConnectionState != "" {
		pipe.ZRem(ctx, deviceStateIndexKey+device.ConnectionState, deviceID)
	}

	_, err = pipe.Exec(ctx)
	if err != nil {
		return fmt.Errorf("failed to delete device: %w", err)
	}

	r.logger.Info("device deleted", "device_id", deviceID)

	return nil
}

// Count returns the total number of devices
func (r *Registry) Count(ctx context.Context) (int64, error) {
	count, err := r.redis.ZCard(ctx, deviceIndexKey).Result()
	if err != nil {
		return 0, fmt.Errorf("failed to count devices: %w", err)
	}
	return count, nil
}

// UpdateLastSeen updates the last seen timestamp for a device
func (r *Registry) UpdateLastSeen(ctx context.Context, deviceID string) error {
	device, err := r.Get(ctx, deviceID)
	if err != nil {
		return err
	}

	device.LastSeen = time.Now()
	return r.Register(ctx, device)
}
