package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/stepherg/devicemgr/internal/backend/talaria"
	"github.com/stepherg/devicemgr/internal/backend/tr1d1um"
	"github.com/stepherg/devicemgr/internal/device"
	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// DeviceHandler handles device-related API requests
type DeviceHandler struct {
	talariaClient *talaria.Client
	tr1d1umClient *tr1d1um.Client
	registry      *device.Registry
	logger        *slog.Logger
	metrics       *observability.Metrics
}

// NewDeviceHandler creates a new device handler
func NewDeviceHandler(talariaClient *talaria.Client, tr1d1umClient *tr1d1um.Client, registry *device.Registry, logger *slog.Logger, metrics *observability.Metrics) *DeviceHandler {
	return &DeviceHandler{
		talariaClient: talariaClient,
		tr1d1umClient: tr1d1umClient,
		registry:      registry,
		logger:        logger,
		metrics:       metrics,
	}
}

// normalizeDeviceID removes the "mac:" prefix and any colons from device IDs
// Converts "mac:1a92dc221347" to "1a92dc221347"
func normalizeDeviceID(id string) string {
	// Remove "mac:" prefix if present
	id = strings.TrimPrefix(id, "mac:")
	// Remove any remaining colons
	return strings.ReplaceAll(id, ":", "")
}

// toBackendDeviceID converts our normalized ID to the format expected by backends
// Converts "1a92dc221347" to "mac:1a92dc221347"
func toBackendDeviceID(id string) string {
	// If it already has the prefix, return as-is
	if strings.HasPrefix(id, "mac:") {
		return id
	}
	return "mac:" + id
}

// ListDevices handles GET /devices
// Returns a paginated list of devices with optional filtering
func (h *DeviceHandler) ListDevices(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Parse query parameters
	query := r.URL.Query()

	// Pagination
	limit, _ := strconv.Atoi(query.Get("limit"))
	offset, _ := strconv.Atoi(query.Get("offset"))

	// Filters
	model := query.Get("model")
	connectionState := query.Get("connection_state")
	sort := query.Get("sort")
	search := query.Get("search")

	// Set defaults
	if limit <= 0 {
		limit = 50
	}
	if limit > 500 {
		limit = 500
	}

	h.logger.InfoContext(ctx, "listing devices",
		slog.Int("limit", limit),
		slog.Int("offset", offset),
		slog.String("model", model),
		slog.String("state", connectionState),
		slog.String("sort", sort),
		slog.String("search", search),
	)

	// Get device list from Talaria
	talariaDevices, err := h.talariaClient.ListDevices(ctx)
	if err != nil {
		h.logger.ErrorContext(ctx, "failed to fetch devices from Talaria",
			slog.String("error", err.Error()))
		http.Error(w, "Failed to fetch devices", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	// Convert Talaria devices to registry devices
	devices := make([]device.Device, 0, len(talariaDevices))
	now := time.Now().UTC()

	for _, td := range talariaDevices {
		// Normalize device ID (remove "mac:" prefix)
		normalizedID := normalizeDeviceID(td.ID)

		// Check if device exists in registry to get cached data
		existingDev, err := h.registry.Get(ctx, normalizedID)

		var firstSeen time.Time
		var model, firmwareVersion string

		if err == nil && existingDev != nil {
			// Preserve existing data
			if !existingDev.FirstSeen.IsZero() {
				firstSeen = existingDev.FirstSeen.UTC()
			}
			model = existingDev.Model
			firmwareVersion = existingDev.FirmwareVersion
		}

		// Set firstSeen for new devices
		if firstSeen.IsZero() {
			if !td.Statistics.ConnectedAt.IsZero() {
				firstSeen = td.Statistics.ConnectedAt.UTC()
			} else {
				firstSeen = now
			}
		}

		dev := device.Device{
			ID:              normalizedID,
			Model:           model,
			FirmwareVersion: firmwareVersion,
			ConnectionState: "online", // All devices in list are connected
			LastSeen:        td.Statistics.ConnectedAt.UTC(),
			FirstSeen:       firstSeen,
			UpdatedAt:       now,
		}
		devices = append(devices, dev)

		// Enrich device with model and firmware from TR1D1UM (async)
		// This updates the cache with fresh data for next time
		go h.enrichDeviceInfo(context.Background(), &dev)
	}

	// Apply filters and pagination
	opts := device.ListOptions{
		Limit:           limit,
		Offset:          offset,
		Model:           model,
		ConnectionState: connectionState,
		Sort:            sort,
		Search:          search,
	}

	// Apply filtering in memory
	filtered := h.applyFilters(devices, opts)

	// Build response
	deviceList := &device.DeviceList{
		Items:   filtered,
		Total:   len(talariaDevices),
		Limit:   limit,
		Offset:  offset,
		HasMore: (offset + len(filtered)) < len(talariaDevices),
	}

	// Return device list as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(deviceList); err != nil {
		h.logger.ErrorContext(ctx, "failed to encode response",
			slog.String("error", err.Error()))
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)

	h.logger.InfoContext(ctx, "devices listed successfully",
		slog.Int("total", len(talariaDevices)),
		slog.Int("returned", len(filtered)),
		slog.Duration("duration", time.Since(start)))
}

// applyFilters applies filtering, search, and pagination to device list
func (h *DeviceHandler) applyFilters(devices []device.Device, opts device.ListOptions) []device.Device {
	filtered := make([]device.Device, 0, len(devices))

	for _, d := range devices {
		// Apply model filter
		if opts.Model != "" && d.Model != opts.Model {
			continue
		}

		// Apply connection state filter
		if opts.ConnectionState != "" && d.ConnectionState != opts.ConnectionState {
			continue
		}

		// Apply search filter (searches ID, model, firmware)
		if opts.Search != "" {
			searchLower := strings.ToLower(opts.Search)
			if !strings.Contains(strings.ToLower(d.ID), searchLower) &&
				!strings.Contains(strings.ToLower(d.Model), searchLower) &&
				!strings.Contains(strings.ToLower(d.FirmwareVersion), searchLower) {
				continue
			}
		}

		filtered = append(filtered, d)
	}

	// Apply sorting
	// (Future: implement sorting by various fields)

	// Apply pagination
	start := opts.Offset
	end := opts.Offset + opts.Limit

	if start > len(filtered) {
		return []device.Device{}
	}
	if end > len(filtered) {
		end = len(filtered)
	}

	return filtered[start:end]
}

// enrichDeviceInfo fetches model and firmware info from TR1D1UM and updates the cache
// This runs asynchronously to avoid blocking the main request
func (h *DeviceHandler) enrichDeviceInfo(ctx context.Context, dev *device.Device) {
	if h.tr1d1umClient == nil {
		return // TR1D1UM client not configured
	}

	// Convert to backend format (add "mac:" prefix) for TR1D1UM call
	backendID := toBackendDeviceID(dev.ID)

	// Fetch model name and software version from TR1D1UM
	params, err := h.tr1d1umClient.GetDeviceParameters(ctx, backendID, []string{
		"Device.DeviceInfo.ModelName",
		"Device.DeviceInfo.SoftwareVersion",
	})

	if err != nil {
		h.logger.Debug("failed to fetch device info from TR1D1UM",
			slog.String("device_id", dev.ID),
			slog.String("error", err.Error()))
		return
	}

	if params.StatusCode != 200 {
		h.logger.Debug("TR1D1UM returned non-success status",
			slog.String("device_id", dev.ID),
			slog.Int("status_code", params.StatusCode),
			slog.String("message", params.Message))
		return
	}

	// Extract model and firmware from parameters
	for _, param := range params.Parameters {
		switch param.Name {
		case "Device.DeviceInfo.ModelName":
			if val, ok := param.Value.(string); ok && val != "" {
				dev.Model = val
			}
		case "Device.DeviceInfo.SoftwareVersion":
			if val, ok := param.Value.(string); ok && val != "" {
				dev.FirmwareVersion = val
			}
		}
	}

	// Update the cache with enriched data
	if err := h.registry.Register(ctx, dev); err != nil {
		h.logger.Error("failed to update device cache with enriched info",
			slog.String("device_id", dev.ID),
			slog.String("error", err.Error()))
		return
	}

	h.logger.Debug("device info enriched from TR1D1UM",
		slog.String("device_id", dev.ID),
		slog.String("model", dev.Model),
		slog.String("firmware", dev.FirmwareVersion))
}

// GetDevice handles GET /devices/{deviceId}
// Fetches device information from Talaria and enriches with cached data
func (h *DeviceHandler) GetDevice(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Extract device ID from context (set by router)
	deviceID, ok := ctx.Value("deviceID").(string)
	if !ok || deviceID == "" {
		h.logger.WarnContext(ctx, "missing device ID in request context")
		http.Error(w, "Invalid device ID", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate MAC address format (basic validation)
	if !isValidMACAddress(deviceID) {
		h.logger.WarnContext(ctx, "invalid MAC address format",
			slog.String("device_id", deviceID))
		http.Error(w, "Invalid MAC address format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.InfoContext(ctx, "fetching device info",
		slog.String("device_id", deviceID))

	// Convert to backend format for Talaria call
	backendID := toBackendDeviceID(deviceID)

	// Fetch device from Talaria (checks if device is connected)
	talariaDevice, err := h.talariaClient.GetDevice(ctx, backendID)
	if err != nil {
		h.logger.ErrorContext(ctx, "failed to fetch device",
			slog.String("device_id", deviceID),
			slog.String("error", err.Error()))

		// Determine appropriate HTTP status code
		statusCode := http.StatusInternalServerError
		errorMessage := "Failed to fetch device information"

		// Check if it's a "not found" error
		if isNotFoundError(err) {
			statusCode = http.StatusNotFound
			errorMessage = "Device not found"
		} else if isServiceUnavailableError(err) {
			statusCode = http.StatusServiceUnavailable
			errorMessage = "Backend service unavailable"
		}

		http.Error(w, errorMessage, statusCode)
		h.recordMetrics(r.Method, r.URL.Path, statusCode, start)
		return
	}

	// Normalize device ID
	normalizedID := normalizeDeviceID(talariaDevice.ID)

	// Convert to device.Device for enrichment
	dev := &device.Device{
		ID:              normalizedID,
		Model:           talariaDevice.Model,
		FirmwareVersion: talariaDevice.FirmwareVersion,
		ConnectionState: string(talariaDevice.ConnectionState),
		LastSeen:        talariaDevice.LastSeen,
		Capabilities:    talariaDevice.Capabilities,
		Tags:            talariaDevice.Tags,
		FirstSeen:       time.Now().UTC(),
		UpdatedAt:       time.Now().UTC(),
	}

	// Check Redis cache for enriched data (model, firmware_version)
	if h.registry != nil {
		cachedDevice, err := h.registry.Get(ctx, normalizedID)
		if err == nil && cachedDevice != nil {
			// Use cached model and firmware if available
			if cachedDevice.Model != "" {
				dev.Model = cachedDevice.Model
			}
			if cachedDevice.FirmwareVersion != "" {
				dev.FirmwareVersion = cachedDevice.FirmwareVersion
			}
			if !cachedDevice.FirstSeen.IsZero() {
				dev.FirstSeen = cachedDevice.FirstSeen
			}
		}
	}

	// Trigger async enrichment from TR1D1UM
	go h.enrichDeviceInfo(context.Background(), dev)

	// Return device information as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(dev); err != nil {
		h.logger.ErrorContext(ctx, "failed to encode response",
			slog.String("device_id", deviceID),
			slog.String("error", err.Error()))
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetDeviceStatus handles GET /devices/{deviceId}/status
// Fetches real-time device status from Talaria with 5-second caching
func (h *DeviceHandler) GetDeviceStatus(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Extract device ID from context
	deviceID, ok := ctx.Value("deviceID").(string)
	if !ok || deviceID == "" {
		h.logger.WarnContext(ctx, "missing device ID in request context")
		http.Error(w, "Invalid device ID", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate MAC address format
	if !isValidMACAddress(deviceID) {
		h.logger.WarnContext(ctx, "invalid MAC address format",
			slog.String("device_id", deviceID))
		http.Error(w, "Invalid MAC address format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.InfoContext(ctx, "fetching device status",
		slog.String("device_id", deviceID))

	// Convert to backend format for Talaria call
	backendID := toBackendDeviceID(deviceID)

	// Fetch device statistics from Talaria (with 5-second cache)
	status, err := h.talariaClient.GetDeviceStats(ctx, backendID)
	if err != nil {
		h.logger.ErrorContext(ctx, "failed to fetch device status",
			slog.String("device_id", deviceID),
			slog.String("error", err.Error()))

		// Determine appropriate HTTP status code
		statusCode := http.StatusInternalServerError
		errorMessage := "Failed to fetch device status"

		if isNotFoundError(err) {
			statusCode = http.StatusNotFound
			errorMessage = "Device not found"
		} else if isServiceUnavailableError(err) {
			statusCode = http.StatusServiceUnavailable
			errorMessage = "Backend service unavailable - circuit breaker open"
		}

		http.Error(w, errorMessage, statusCode)
		h.recordMetrics(r.Method, r.URL.Path, statusCode, start)
		return
	}

	// Normalize device ID in response
	status.DeviceID = normalizeDeviceID(status.DeviceID)

	// Return device status as JSON
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)

	if err := json.NewEncoder(w).Encode(status); err != nil {
		h.logger.ErrorContext(ctx, "failed to encode response",
			slog.String("device_id", deviceID),
			slog.String("error", err.Error()))
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// recordMetrics records HTTP request metrics
func (h *DeviceHandler) recordMetrics(method, path string, statusCode int, start time.Time) {
	duration := time.Since(start).Seconds()

	// Increment request counter
	h.metrics.HTTPRequestsTotal.WithLabelValues(
		method,
		path,
		fmt.Sprintf("%d", statusCode),
	).Inc()

	// Record request duration
	h.metrics.HTTPRequestDuration.WithLabelValues(
		method,
		path,
	).Observe(duration)
}

// Helper functions

// isValidMACAddress validates MAC address format
// Accepts 12 hex characters without separators (e.g., 1a92dc221347)
func isValidMACAddress(mac string) bool {
	if mac == "" {
		return false
	}

	// Only accept no-separator format (12 hex characters)
	if len(mac) != 12 {
		return false
	}

	// Validate all characters are hex
	for _, c := range mac {
		if !((c >= '0' && c <= '9') || (c >= 'a' && c <= 'f') || (c >= 'A' && c <= 'F')) {
			return false
		}
	}

	return true
}

// isNotFoundError checks if error indicates resource not found
func isNotFoundError(err error) bool {
	// Check for common "not found" error messages
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "device not found") ||
		strings.Contains(errStr, "not found") ||
		strings.Contains(errStr, "404")
}

// isServiceUnavailableError checks if error indicates service unavailable
func isServiceUnavailableError(err error) bool {
	// Check for circuit breaker or service unavailable errors
	errStr := strings.ToLower(err.Error())
	return strings.Contains(errStr, "circuit breaker") ||
		strings.Contains(errStr, "service unavailable") ||
		strings.Contains(errStr, "backend unavailable") ||
		strings.Contains(errStr, "503")
}

// registerDevice registers or updates a device in the registry
// This runs asynchronously to not block the request
func (h *DeviceHandler) registerDevice(ctx context.Context, domainDevice *domain.Device) {
	if h.registry == nil {
		return
	}

	// Convert domain.Device to device.Device
	dev := &device.Device{
		ID:              domainDevice.ID,
		Model:           domainDevice.Model,
		FirmwareVersion: domainDevice.FirmwareVersion,
		ConnectionState: string(domainDevice.ConnectionState),
		LastSeen:        time.Now(),
		Capabilities:    domainDevice.Capabilities,
		Tags:            domainDevice.Tags,
	}

	// Register in background (don't fail the request if registry fails)
	if err := h.registry.Register(ctx, dev); err != nil {
		h.logger.Warn("failed to register device in registry",
			slog.String("device_id", dev.ID),
			slog.String("error", err.Error()),
		)
	}
}
