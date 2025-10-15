package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
	"github.com/google/uuid"
)

// CommandClient defines the interface for command execution backend
type CommandClient interface {
	ExecuteCommand(ctx context.Context, deviceID, commandType string, params map[string]interface{}) (*domain.Command, error)
	GetCommand(ctx context.Context, commandID string) (*domain.Command, error)
	ListCommands(ctx context.Context, deviceID string, status domain.CommandStatus, limit, offset int) ([]*domain.Command, int, error)
	Health(ctx context.Context) error
}

// CommandHandler handles device command execution operations
type CommandHandler struct {
	client  CommandClient
	logger  *slog.Logger
	metrics *observability.Metrics
}

// NewCommandHandler creates a new command handler
func NewCommandHandler(client CommandClient, logger *slog.Logger, metrics *observability.Metrics) *CommandHandler {
	return &CommandHandler{
		client:  client,
		logger:  logger,
		metrics: metrics,
	}
}

// CommandRequest represents a command execution request
type CommandRequest struct {
	Type       string                 `json:"type"`
	Parameters map[string]interface{} `json:"parameters,omitempty"`
}

// CommandListResponse represents a list of commands with pagination
type CommandListResponse struct {
	Items  []*domain.Command `json:"items"`
	Total  int               `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

// ExecuteCommand handles POST /v1/devices/{deviceId}/commands
func (h *CommandHandler) ExecuteCommand(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	deviceID := r.PathValue("deviceId") // Fixed: camelCase to match route definition

	// Validate MAC address format
	if !isValidMACAddress(deviceID) {
		h.logger.Warn("invalid MAC address format", "device_id", deviceID)
		http.Error(w, "Invalid device ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Parse request body
	var req CommandRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Warn("invalid request body", "device_id", deviceID, "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate command type
	if strings.TrimSpace(req.Type) == "" {
		h.logger.Warn("empty command type", "device_id", deviceID)
		http.Error(w, "Command type is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("executing device command", "device_id", deviceID, "command_type", req.Type)

	// Execute command via client
	command, err := h.client.ExecuteCommand(ctx, deviceID, req.Type, req.Parameters)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errorMessage := "Failed to execute command"

		if isServiceUnavailableError(err) {
			statusCode = http.StatusServiceUnavailable
			errorMessage = "Service unavailable"
		}

		h.logger.Error("failed to execute command", "device_id", deviceID, "error", err)
		http.Error(w, errorMessage, statusCode)
		h.recordMetrics(r.Method, r.URL.Path, statusCode, start)
		return
	}

	h.logger.Info("command accepted", "device_id", deviceID, "command_id", command.ID)

	// Return 202 Accepted with command details
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusAccepted)
	json.NewEncoder(w).Encode(command)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusAccepted, start)
}

// GetCommand handles GET /v1/commands/{commandId}
func (h *CommandHandler) GetCommand(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	commandID := r.PathValue("commandID")

	// Validate UUID format
	if !isValidUUID(commandID) {
		h.logger.Warn("invalid command ID format", "command_id", commandID)
		http.Error(w, "Invalid command ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("fetching command status", "command_id", commandID)

	// Get command from client
	command, err := h.client.GetCommand(ctx, commandID)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errorMessage := "Failed to fetch command"

		if isNotFoundError(err) {
			statusCode = http.StatusNotFound
			errorMessage = "Command not found"
		} else if isServiceUnavailableError(err) {
			statusCode = http.StatusServiceUnavailable
			errorMessage = "Service unavailable"
		}

		h.logger.Error("failed to fetch command", "command_id", commandID, "error", err)
		http.Error(w, errorMessage, statusCode)
		h.recordMetrics(r.Method, r.URL.Path, statusCode, start)
		return
	}

	h.logger.Info("command retrieved", "command_id", commandID, "status", command.Status)

	// Return command
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(command)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ListCommands handles GET /v1/devices/{deviceId}/commands
func (h *CommandHandler) ListCommands(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	deviceID := r.PathValue("deviceId") // Fixed: camelCase to match route definition

	// Validate MAC address format
	if !isValidMACAddress(deviceID) {
		h.logger.Warn("invalid MAC address format", "device_id", deviceID)
		http.Error(w, "Invalid device ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Parse query parameters
	status := domain.CommandStatus(r.URL.Query().Get("status"))
	limit, _ := strconv.Atoi(r.URL.Query().Get("limit"))
	offset, _ := strconv.Atoi(r.URL.Query().Get("offset"))

	// Set defaults
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	if offset < 0 {
		offset = 0
	}

	h.logger.Info("listing commands", "device_id", deviceID, "status", status, "limit", limit, "offset", offset)

	// List commands from client
	commands, total, err := h.client.ListCommands(ctx, deviceID, status, limit, offset)
	if err != nil {
		statusCode := http.StatusInternalServerError
		errorMessage := "Failed to list commands"

		if isServiceUnavailableError(err) {
			statusCode = http.StatusServiceUnavailable
			errorMessage = "Service unavailable"
		}

		h.logger.Error("failed to list commands", "device_id", deviceID, "error", err)
		http.Error(w, errorMessage, statusCode)
		h.recordMetrics(r.Method, r.URL.Path, statusCode, start)
		return
	}

	h.logger.Info("commands retrieved", "device_id", deviceID, "total", total, "returned", len(commands))

	// Return command list
	response := CommandListResponse{
		Items:  commands,
		Total:  total,
		Limit:  limit,
		Offset: offset,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// isValidUUID validates UUID format
func isValidUUID(s string) bool {
	uuidRegex := regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)
	return uuidRegex.MatchString(strings.ToLower(s))
}

// recordMetrics records HTTP metrics
func (h *CommandHandler) recordMetrics(method, path string, statusCode int, start time.Time) {
	duration := time.Since(start).Seconds()
	h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, fmt.Sprintf("%d", statusCode)).Inc()
	h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
}

// InMemoryCommandClient implements CommandClient interface with in-memory storage
// This is an MVP implementation - production would use Redis for HA
type InMemoryCommandClient struct {
	commands sync.Map // map[commandID]*domain.Command
	logger   *slog.Logger
}

// NewInMemoryCommandClient creates a new in-memory command client
func NewInMemoryCommandClient(logger *slog.Logger) *InMemoryCommandClient {
	return &InMemoryCommandClient{
		logger: logger,
	}
}

// ExecuteCommand creates and stores a command, then returns it
func (c *InMemoryCommandClient) ExecuteCommand(ctx context.Context, deviceID, commandType string, params map[string]interface{}) (*domain.Command, error) {
	// Generate UUID
	commandID := uuid.New().String()
	now := time.Now()

	// Create command
	command := &domain.Command{
		ID:         commandID,
		DeviceID:   deviceID,
		Type:       commandType,
		Parameters: params,
		Status:     domain.CommandStatusPending,
		CreatedAt:  now,
		UpdatedAt:  now,
	}

	// Store command
	c.commands.Store(commandID, command)

	c.logger.Info("command created", "command_id", commandID, "device_id", deviceID, "type", commandType)

	// TODO: In Phase 6 full implementation, send WRP message to Talaria here
	// For MVP, command stays in pending state

	return command, nil
}

// GetCommand retrieves a command by ID
func (c *InMemoryCommandClient) GetCommand(ctx context.Context, commandID string) (*domain.Command, error) {
	val, ok := c.commands.Load(commandID)
	if !ok {
		return nil, domain.ErrNotFound
	}

	command, ok := val.(*domain.Command)
	if !ok {
		return nil, fmt.Errorf("invalid command type")
	}

	return command, nil
}

// ListCommands retrieves commands for a device with optional filtering
func (c *InMemoryCommandClient) ListCommands(ctx context.Context, deviceID string, status domain.CommandStatus, limit, offset int) ([]*domain.Command, int, error) {
	var commands []*domain.Command

	// Collect matching commands
	c.commands.Range(func(key, value interface{}) bool {
		command, ok := value.(*domain.Command)
		if !ok {
			return true // continue
		}

		// Filter by device ID
		if command.DeviceID != deviceID {
			return true // continue
		}

		// Filter by status if specified
		if status != "" && command.Status != status {
			return true // continue
		}

		commands = append(commands, command)
		return true // continue
	})

	total := len(commands)

	// Apply pagination
	if offset >= len(commands) {
		commands = []*domain.Command{}
	} else {
		end := offset + limit
		if end > len(commands) {
			end = len(commands)
		}
		commands = commands[offset:end]
	}

	return commands, total, nil
}

// Health checks if the command service is healthy
func (c *InMemoryCommandClient) Health(ctx context.Context) error {
	// In-memory storage is always healthy
	return nil
}
