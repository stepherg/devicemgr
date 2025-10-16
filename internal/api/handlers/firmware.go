package handlers

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"sync"
	"time"

	xconfadmin "github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// FirmwareConfigClient defines the interface for firmware config operations
type FirmwareConfigClient interface {
	// Firmware Configs
	ListFirmwareConfigs(ctx context.Context) ([]*domain.FirmwareConfig, error)
	GetFirmwareConfig(ctx context.Context, id string) (*domain.FirmwareConfig, error)
	CreateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error
	UpdateFirmwareConfig(ctx context.Context, config *domain.FirmwareConfig) error
	DeleteFirmwareConfig(ctx context.Context, id string) error
	GetFirmwareConfigsByModel(ctx context.Context, modelID string) ([]*domain.FirmwareConfig, error)
	FilterFirmwareConfigs(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareConfig, error)
	BulkCreateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error
	BulkUpdateFirmwareConfigs(ctx context.Context, configs []*domain.FirmwareConfig) error

	// Firmware Rules
	ListFirmwareRules(ctx context.Context) ([]*domain.FirmwareRule, error)
	GetFirmwareRule(ctx context.Context, id string) (*domain.FirmwareRule, error)
	CreateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error
	UpdateFirmwareRule(ctx context.Context, rule *domain.FirmwareRule) error
	DeleteFirmwareRule(ctx context.Context, id string) error
	FilterFirmwareRules(ctx context.Context, filter map[string]interface{}) ([]*domain.FirmwareRule, error)
	BulkCreateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error
	BulkUpdateFirmwareRules(ctx context.Context, rules []*domain.FirmwareRule) error

	// Firmware Rule Templates
	ListFirmwareRuleTemplates(ctx context.Context) ([]*domain.FirmwareRuleTemplate, error)
	GetFirmwareRuleTemplate(ctx context.Context, id string) (*domain.FirmwareRuleTemplate, error)
	CreateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error
	UpdateFirmwareRuleTemplate(ctx context.Context, template *domain.FirmwareRuleTemplate) error
	DeleteFirmwareRuleTemplate(ctx context.Context, id string) error
	ExportFirmwareRuleTemplate(ctx context.Context, id string) ([]byte, error)
	ExportAllFirmwareRuleTemplates(ctx context.Context) ([]byte, error)
	ImportFirmwareRuleTemplate(ctx context.Context, data []byte) error
}

// FirmwareHandler handles firmware-related HTTP requests
type FirmwareHandler struct {
	client  FirmwareConfigClient
	logger  *slog.Logger
	metrics *observability.Metrics
	// simple in-memory cache for listing configs
	configsCache    []*domain.FirmwareConfig
	configsCacheAt  time.Time
	configsCacheTTL time.Duration
	configsMu       sync.RWMutex
}

// NewFirmwareHandler creates a new firmware handler
func NewFirmwareHandler(client FirmwareConfigClient, logger *slog.Logger, metrics *observability.Metrics) *FirmwareHandler {
	return &FirmwareHandler{
		client:  client,
		logger:  logger,
		metrics: metrics,
		// default TTL ensures quick repeated calls are served from memory
		configsCacheTTL: 5 * time.Second,
	}
}

// ========== Firmware Config Handlers ==========

// ListFirmwareConfigs handles GET /api/v1/firmware/configs
func (h *FirmwareHandler) ListFirmwareConfigs(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing firmware configs")

	// Return cached value if present and not expired
	h.configsMu.RLock()
	cached := h.configsCache
	cachedAt := h.configsCacheAt
	h.configsMu.RUnlock()
	if cached != nil && time.Since(cachedAt) < h.configsCacheTTL {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		if err := json.NewEncoder(w).Encode(cached); err != nil {
			h.logger.Error("failed to encode firmware configs response (cache)", "error", err)
		}
		h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
		return
	}

	configs, err := h.client.ListFirmwareConfigs(ctx)
	if err != nil {
		h.logger.Error("failed to list firmware configs", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	// Update cache on success
	h.configsMu.Lock()
	h.configsCache = configs
	h.configsCacheAt = time.Now()
	h.configsMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(configs); err != nil {
		h.logger.Error("failed to encode firmware configs response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetFirmwareConfig handles GET /api/v1/firmware/configs/{id}
func (h *FirmwareHandler) GetFirmwareConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware config ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting firmware config", "id", id)

	config, err := h.client.GetFirmwareConfig(ctx, id)
	if err != nil {
		h.logger.Error("failed to get firmware config", "id", id, "error", err)
		http.Error(w, "Firmware config not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(config); err != nil {
		h.logger.Error("failed to encode firmware config response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateFirmwareConfig handles POST /api/v1/firmware/configs
func (h *FirmwareHandler) CreateFirmwareConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Read raw body first so we can support both snake_case and camelCase fields
	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("failed to read request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	// Flexible input struct accepting both naming conventions
	var in struct {
		ID                     string                 `json:"id"`
		Description            string                 `json:"description"`
		FirmwareVersionSnake   string                 `json:"firmware_version"`
		FirmwareVersionCamel   string                 `json:"firmwareVersion"`
		ApplicationTypeSnake   string                 `json:"application_type"`
		ApplicationTypeCamel   string                 `json:"applicationType"`
		Model                  string                 `json:"model"`
		SupportedModelsSnake   []string               `json:"supported_models"`
		SupportedModelIdsCamel []string               `json:"supportedModelIds"`
		Properties             map[string]interface{} `json:"properties"`
		FirmwareFilename       string                 `json:"firmwareFilename"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Map to domain
	config := domain.FirmwareConfig{
		ID:              in.ID,
		Description:     in.Description,
		FirmwareVersion: firstNonEmpty(in.FirmwareVersionSnake, in.FirmwareVersionCamel),
		Model:           in.Model,
		SupportedModels: coalesceSlice(in.SupportedModelsSnake, in.SupportedModelIdsCamel),
		ApplicationType: firstNonEmpty(in.ApplicationTypeSnake, in.ApplicationTypeCamel),
		Properties:      in.Properties,
	}
	if config.Properties == nil {
		config.Properties = make(map[string]interface{})
	}
	// If top-level firmwareFilename provided, mirror into properties for transform to pick up
	if in.FirmwareFilename != "" {
		if _, ok := config.Properties["firmwareFilename"]; !ok {
			config.Properties["firmwareFilename"] = in.FirmwareFilename
		}
	}

	if config.ID == "" {
		http.Error(w, "Firmware config ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("creating firmware config", "id", config.ID)

	config.UpdatedAt = time.Now()

	if err := h.client.CreateFirmwareConfig(ctx, &config); err != nil {
		// Propagate upstream status when available
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			h.logger.Error("failed to create firmware config", "status", he.StatusCode, "error", he.Body)
			http.Error(w, he.Body, he.StatusCode)
			h.recordMetrics(r.Method, r.URL.Path, he.StatusCode, start)
			return
		}
		h.logger.Error("failed to create firmware config", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	// Invalidate cache after mutation
	h.configsMu.Lock()
	h.configsCache = nil
	h.configsMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(config); err != nil {
		h.logger.Error("failed to encode firmware config response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateFirmwareConfig handles PUT /api/v1/firmware/configs
func (h *FirmwareHandler) UpdateFirmwareConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("failed to read request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	var in struct {
		ID                     string                 `json:"id"`
		Description            string                 `json:"description"`
		FirmwareVersionSnake   string                 `json:"firmware_version"`
		FirmwareVersionCamel   string                 `json:"firmwareVersion"`
		ApplicationTypeSnake   string                 `json:"application_type"`
		ApplicationTypeCamel   string                 `json:"applicationType"`
		Model                  string                 `json:"model"`
		SupportedModelsSnake   []string               `json:"supported_models"`
		SupportedModelIdsCamel []string               `json:"supportedModelIds"`
		Properties             map[string]interface{} `json:"properties"`
		FirmwareFilename       string                 `json:"firmwareFilename"`
	}
	if err := json.Unmarshal(body, &in); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	config := domain.FirmwareConfig{
		ID:              in.ID,
		Description:     in.Description,
		FirmwareVersion: firstNonEmpty(in.FirmwareVersionSnake, in.FirmwareVersionCamel),
		Model:           in.Model,
		SupportedModels: coalesceSlice(in.SupportedModelsSnake, in.SupportedModelIdsCamel),
		ApplicationType: firstNonEmpty(in.ApplicationTypeSnake, in.ApplicationTypeCamel),
		Properties:      in.Properties,
	}
	if config.Properties == nil {
		config.Properties = make(map[string]interface{})
	}
	if in.FirmwareFilename != "" {
		if _, ok := config.Properties["firmwareFilename"]; !ok {
			config.Properties["firmwareFilename"] = in.FirmwareFilename
		}
	}

	if config.ID == "" {
		http.Error(w, "Firmware config ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("updating firmware config", "id", config.ID)

	config.UpdatedAt = time.Now()

	if err := h.client.UpdateFirmwareConfig(ctx, &config); err != nil {
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			h.logger.Error("failed to update firmware config", "status", he.StatusCode, "error", he.Body)
			http.Error(w, he.Body, he.StatusCode)
			h.recordMetrics(r.Method, r.URL.Path, he.StatusCode, start)
			return
		}
		h.logger.Error("failed to update firmware config", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	// Invalidate cache after mutation
	h.configsMu.Lock()
	h.configsCache = nil
	h.configsMu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(config); err != nil {
		h.logger.Error("failed to encode firmware config response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteFirmwareConfig handles DELETE /api/v1/firmware/configs/{id}
func (h *FirmwareHandler) DeleteFirmwareConfig(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware config ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting firmware config", "id", id)

	if err := h.client.DeleteFirmwareConfig(ctx, id); err != nil {
		h.logger.Error("failed to delete firmware config", "id", id, "error", err)
		http.Error(w, "Failed to delete firmware config", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	// Invalidate cache after mutation
	h.configsMu.Lock()
	h.configsCache = nil
	h.configsMu.Unlock()

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// GetFirmwareConfigsByModel handles GET /api/v1/firmware/configs/model/{id}
func (h *FirmwareHandler) GetFirmwareConfigsByModel(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	modelID := r.PathValue("id")
	if modelID == "" {
		http.Error(w, "Model ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting firmware configs by model", "modelID", modelID)

	configs, err := h.client.GetFirmwareConfigsByModel(ctx, modelID)
	if err != nil {
		h.logger.Error("failed to get firmware configs by model", "modelID", modelID, "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(configs); err != nil {
		h.logger.Error("failed to encode firmware configs response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// FilterFirmwareConfigs handles POST /api/v1/firmware/configs/filtered
func (h *FirmwareHandler) FilterFirmwareConfigs(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("filtering firmware configs", "filter", filter)

	configs, err := h.client.FilterFirmwareConfigs(ctx, filter)
	if err != nil {
		h.logger.Error("failed to filter firmware configs", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(configs); err != nil {
		h.logger.Error("failed to encode firmware configs response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// BulkCreateFirmwareConfigs handles POST /api/v1/firmware/configs/entities
func (h *FirmwareHandler) BulkCreateFirmwareConfigs(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var configs []*domain.FirmwareConfig
	if err := json.NewDecoder(r.Body).Decode(&configs); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("bulk creating firmware configs", "count", len(configs))

	if err := h.client.BulkCreateFirmwareConfigs(ctx, configs); err != nil {
		h.logger.Error("failed to bulk create firmware configs", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	// Invalidate cache after mutation
	h.configsMu.Lock()
	h.configsCache = nil
	h.configsMu.Unlock()

	w.WriteHeader(http.StatusCreated)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// BulkUpdateFirmwareConfigs handles PUT /api/v1/firmware/configs/entities
func (h *FirmwareHandler) BulkUpdateFirmwareConfigs(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var configs []*domain.FirmwareConfig
	if err := json.NewDecoder(r.Body).Decode(&configs); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("bulk updating firmware configs", "count", len(configs))

	if err := h.client.BulkUpdateFirmwareConfigs(ctx, configs); err != nil {
		h.logger.Error("failed to bulk update firmware configs", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	// Invalidate cache after mutation
	h.configsCache = nil

	w.WriteHeader(http.StatusOK)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ========== Firmware Rule Handlers (continued in next section) ==========

// firstNonEmpty returns the first non-empty string among inputs
func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if v != "" {
			return v
		}
	}
	return ""
}

// coalesceSlice returns a if it has elements, otherwise b
func coalesceSlice(a, b []string) []string {
	if len(a) > 0 {
		return a
	}
	if len(b) > 0 {
		return b
	}
	return nil
}

// ListFirmwareRules handles GET /api/v1/firmware/rules
func (h *FirmwareHandler) ListFirmwareRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing firmware rules")

	rules, err := h.client.ListFirmwareRules(ctx)
	if err != nil {
		h.logger.Error("failed to list firmware rules", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rules); err != nil {
		h.logger.Error("failed to encode firmware rules response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetFirmwareRule handles GET /api/v1/firmware/rules/{id}
func (h *FirmwareHandler) GetFirmwareRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware rule ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting firmware rule", "id", id)

	rule, err := h.client.GetFirmwareRule(ctx, id)
	if err != nil {
		h.logger.Error("failed to get firmware rule", "id", id, "error", err)
		http.Error(w, "Firmware rule not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rule); err != nil {
		h.logger.Error("failed to encode firmware rule response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateFirmwareRule handles POST /api/v1/firmware/rules
func (h *FirmwareHandler) CreateFirmwareRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rule domain.FirmwareRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("creating firmware rule", "id", rule.ID)

	rule.UpdatedAt = time.Now()

	if err := h.client.CreateFirmwareRule(ctx, &rule); err != nil {
		h.logger.Error("failed to create firmware rule", "error", err)
		http.Error(w, "Failed to create firmware rule", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(rule); err != nil {
		h.logger.Error("failed to encode firmware rule response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateFirmwareRule handles PUT /api/v1/firmware/rules
func (h *FirmwareHandler) UpdateFirmwareRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rule domain.FirmwareRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("updating firmware rule", "id", rule.ID)

	rule.UpdatedAt = time.Now()

	if err := h.client.UpdateFirmwareRule(ctx, &rule); err != nil {
		h.logger.Error("failed to update firmware rule", "error", err)
		http.Error(w, "Failed to update firmware rule", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rule); err != nil {
		h.logger.Error("failed to encode firmware rule response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteFirmwareRule handles DELETE /api/v1/firmware/rules/{id}
func (h *FirmwareHandler) DeleteFirmwareRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware rule ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting firmware rule", "id", id)

	if err := h.client.DeleteFirmwareRule(ctx, id); err != nil {
		h.logger.Error("failed to delete firmware rule", "id", id, "error", err)
		http.Error(w, "Failed to delete firmware rule", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// FilterFirmwareRules handles POST /api/v1/firmware/rules/filtered
func (h *FirmwareHandler) FilterFirmwareRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("filtering firmware rules", "filter", filter)

	rules, err := h.client.FilterFirmwareRules(ctx, filter)
	if err != nil {
		h.logger.Error("failed to filter firmware rules", "error", err)
		http.Error(w, "Failed to filter firmware rules", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rules); err != nil {
		h.logger.Error("failed to encode firmware rules response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// BulkCreateFirmwareRules handles POST /api/v1/firmware/rules/entities
func (h *FirmwareHandler) BulkCreateFirmwareRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rules []*domain.FirmwareRule
	if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("bulk creating firmware rules", "count", len(rules))

	if err := h.client.BulkCreateFirmwareRules(ctx, rules); err != nil {
		h.logger.Error("failed to bulk create firmware rules", "error", err)
		http.Error(w, "Failed to bulk create firmware rules", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusCreated)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// BulkUpdateFirmwareRules handles PUT /api/v1/firmware/rules/entities
func (h *FirmwareHandler) BulkUpdateFirmwareRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rules []*domain.FirmwareRule
	if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("bulk updating firmware rules", "count", len(rules))

	if err := h.client.BulkUpdateFirmwareRules(ctx, rules); err != nil {
		h.logger.Error("failed to bulk update firmware rules", "error", err)
		http.Error(w, "Failed to bulk update firmware rules", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusOK)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ========== Firmware Rule Template Handlers ==========

// ListFirmwareRuleTemplates handles GET /api/v1/firmware/rule-templates
func (h *FirmwareHandler) ListFirmwareRuleTemplates(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing firmware rule templates")

	templates, err := h.client.ListFirmwareRuleTemplates(ctx)
	if err != nil {
		h.logger.Error("failed to list firmware rule templates", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(templates); err != nil {
		h.logger.Error("failed to encode firmware rule templates response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetFirmwareRuleTemplate handles GET /api/v1/firmware/rule-templates/{id}
func (h *FirmwareHandler) GetFirmwareRuleTemplate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware rule template ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting firmware rule template", "id", id)

	template, err := h.client.GetFirmwareRuleTemplate(ctx, id)
	if err != nil {
		h.logger.Error("failed to get firmware rule template", "id", id, "error", err)
		http.Error(w, "Firmware rule template not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(template); err != nil {
		h.logger.Error("failed to encode firmware rule template response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateFirmwareRuleTemplate handles POST /api/v1/firmware/rule-templates
func (h *FirmwareHandler) CreateFirmwareRuleTemplate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var template domain.FirmwareRuleTemplate
	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("creating firmware rule template", "id", template.ID)

	template.UpdatedAt = time.Now()

	if err := h.client.CreateFirmwareRuleTemplate(ctx, &template); err != nil {
		h.logger.Error("failed to create firmware rule template", "error", err)
		http.Error(w, "Failed to create firmware rule template", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(template); err != nil {
		h.logger.Error("failed to encode firmware rule template response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateFirmwareRuleTemplate handles PUT /api/v1/firmware/rule-templates
func (h *FirmwareHandler) UpdateFirmwareRuleTemplate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var template domain.FirmwareRuleTemplate
	if err := json.NewDecoder(r.Body).Decode(&template); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("updating firmware rule template", "id", template.ID)

	template.UpdatedAt = time.Now()

	if err := h.client.UpdateFirmwareRuleTemplate(ctx, &template); err != nil {
		h.logger.Error("failed to update firmware rule template", "error", err)
		http.Error(w, "Failed to update firmware rule template", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(template); err != nil {
		h.logger.Error("failed to encode firmware rule template response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteFirmwareRuleTemplate handles DELETE /api/v1/firmware/rule-templates/{id}
func (h *FirmwareHandler) DeleteFirmwareRuleTemplate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware rule template ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting firmware rule template", "id", id)

	if err := h.client.DeleteFirmwareRuleTemplate(ctx, id); err != nil {
		h.logger.Error("failed to delete firmware rule template", "id", id, "error", err)
		http.Error(w, "Failed to delete firmware rule template", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// ExportFirmwareRuleTemplate handles GET /api/v1/firmware/rule-templates/{id}/export
func (h *FirmwareHandler) ExportFirmwareRuleTemplate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Firmware rule template ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("exporting firmware rule template", "id", id)

	data, err := h.client.ExportFirmwareRuleTemplate(ctx, id)
	if err != nil {
		h.logger.Error("failed to export firmware rule template", "id", id, "error", err)
		http.Error(w, "Failed to export firmware rule template", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ExportAllFirmwareRuleTemplates handles GET /api/v1/firmware/rule-templates/export
func (h *FirmwareHandler) ExportAllFirmwareRuleTemplates(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("exporting all firmware rule templates")

	data, err := h.client.ExportAllFirmwareRuleTemplates(ctx)
	if err != nil {
		h.logger.Error("failed to export all firmware rule templates", "error", err)
		http.Error(w, "Failed to export firmware rule templates", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	w.Write(data)

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ImportFirmwareRuleTemplate handles POST /api/v1/firmware/rule-templates/import
func (h *FirmwareHandler) ImportFirmwareRuleTemplate(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	data, err := io.ReadAll(r.Body)
	if err != nil {
		h.logger.Error("failed to read request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("importing firmware rule template")

	if err := h.client.ImportFirmwareRuleTemplate(ctx, data); err != nil {
		h.logger.Error("failed to import firmware rule template", "error", err)
		http.Error(w, "Failed to import firmware rule template", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusCreated)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// recordMetrics records HTTP request metrics
func (h *FirmwareHandler) recordMetrics(method, path string, statusCode int, start time.Time) {
	duration := time.Since(start).Seconds()

	if h.metrics != nil {
		h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, http.StatusText(statusCode)).Inc()
		h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}
