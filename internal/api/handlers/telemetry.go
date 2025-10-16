package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"sync"
	"time"

	"github.com/google/uuid"
	xconf "github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// TelemetryClient defines the interface for telemetry operations
type TelemetryClient interface {
	// Rules
	ListRules(ctx context.Context) ([]*domain.TelemetryRule, error)
	GetRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error)
	CreateRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error)
	UpdateRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error)
	DeleteRule(ctx context.Context, ruleID string) error

	// Profiles
	ListProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error)
	GetProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error)
	CreateProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error)
	UpdateProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error)
	DeleteProfile(ctx context.Context, profileID string) error
}

// TelemetryHandler handles telemetry-related HTTP requests
type TelemetryHandler struct {
	client  TelemetryClient
	logger  *slog.Logger
	metrics *observability.Metrics
}

// NewTelemetryHandler creates a new telemetry handler
func NewTelemetryHandler(client TelemetryClient, logger *slog.Logger, metrics *observability.Metrics) *TelemetryHandler {
	return &TelemetryHandler{
		client:  client,
		logger:  logger,
		metrics: metrics,
	}
}

// TelemetryRuleRequest represents the request body for creating/updating rules
type TelemetryRuleRequest struct {
	Name        string                 `json:"name"`
	Description string                 `json:"description,omitempty"`
	Type        string                 `json:"type"`
	Conditions  map[string]interface{} `json:"conditions,omitempty"`
	Schedule    string                 `json:"schedule,omitempty"`
	ProfileID   string                 `json:"profile_id,omitempty"`
	Filters     map[string]string      `json:"filters,omitempty"`
	Active      *bool                  `json:"active,omitempty"`
	Priority    *int                   `json:"priority,omitempty"`
}

// TelemetryProfileRequest represents the request body for creating/updating profiles
type TelemetryProfileRequest struct {
	Name            string              `json:"name"`
	Description     string              `json:"description,omitempty"`
	Enabled         *bool               `json:"enabled,omitempty"`
	UploadURL       string              `json:"upload_url"`
	UploadInterval  int                 `json:"upload_interval"`
	UploadProtocol  string              `json:"upload_protocol"`
	CompressionType string              `json:"compression_type,omitempty"`
	MaxBufferSize   *int                `json:"max_buffer_size,omitempty"`
	RetryPolicy     *domain.RetryPolicy `json:"retry_policy,omitempty"`
	Tags            map[string]string   `json:"tags,omitempty"`
	DeviceFilters   map[string]string   `json:"device_filters,omitempty"`
}

// ========== Telemetry Rule Handlers ==========

// ListRules handles GET /api/v1/telemetry/rules
func (h *TelemetryHandler) ListRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing telemetry rules")

	rules, err := h.client.ListRules(ctx)
	if err != nil {
		h.logger.Error("failed to list telemetry rules", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rules); err != nil {
		h.logger.Error("failed to encode rules response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetRule handles GET /api/v1/telemetry/rules/{ruleId}
func (h *TelemetryHandler) GetRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	ruleID := r.PathValue("ruleId")

	if !isValidUUID(ruleID) {
		http.Error(w, "Invalid rule ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting telemetry rule", "ruleID", ruleID)

	rule, err := h.client.GetRule(ctx, ruleID)
	if err != nil {
		if err == domain.ErrNotFound {
			http.Error(w, "Rule not found", http.StatusNotFound)
			h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
			return
		}
		h.logger.Error("failed to get telemetry rule", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(rule); err != nil {
		h.logger.Error("failed to encode rule response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateRule handles POST /api/v1/telemetry/rules
func (h *TelemetryHandler) CreateRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var req TelemetryRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate required fields
	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if req.Type == "" {
		http.Error(w, "Type is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate ProfileID if provided
	if req.ProfileID != "" && !isValidUUID(req.ProfileID) {
		http.Error(w, "Invalid profile ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Create rule object
	rule := &domain.TelemetryRule{
		ID:          uuid.New().String(),
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Conditions:  req.Conditions,
		Schedule:    req.Schedule,
		ProfileID:   req.ProfileID,
		Filters:     req.Filters,
		Active:      true,
		CreatedAt:   time.Now(),
	}

	if req.Active != nil {
		rule.Active = *req.Active
	}
	if req.Priority != nil {
		rule.Priority = *req.Priority
	}

	h.logger.Info("creating telemetry rule", "name", req.Name, "type", req.Type)

	createdRule, err := h.client.CreateRule(ctx, rule)
	if err != nil {
		if se, ok := err.(*xconf.HTTPStatusError); ok {
			http.Error(w, se.Body, se.StatusCode)
			h.recordMetrics(r.Method, r.URL.Path, se.StatusCode, start)
			return
		}
		h.logger.Error("failed to create telemetry rule", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdRule); err != nil {
		h.logger.Error("failed to encode rule response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateRule handles PUT /api/v1/telemetry/rules/{ruleId}
func (h *TelemetryHandler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	ruleID := r.PathValue("ruleId")

	if !isValidUUID(ruleID) {
		http.Error(w, "Invalid rule ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	var req TelemetryRuleRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate required fields
	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if req.Type == "" {
		http.Error(w, "Type is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate ProfileID if provided
	if req.ProfileID != "" && !isValidUUID(req.ProfileID) {
		http.Error(w, "Invalid profile ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Create rule object
	rule := &domain.TelemetryRule{
		ID:          ruleID,
		Name:        req.Name,
		Description: req.Description,
		Type:        req.Type,
		Conditions:  req.Conditions,
		Schedule:    req.Schedule,
		ProfileID:   req.ProfileID,
		Filters:     req.Filters,
		Active:      true,
		UpdatedAt:   time.Now(),
	}

	if req.Active != nil {
		rule.Active = *req.Active
	}
	if req.Priority != nil {
		rule.Priority = *req.Priority
	}

	h.logger.Info("updating telemetry rule", "ruleID", ruleID)

	updatedRule, err := h.client.UpdateRule(ctx, ruleID, rule)
	if err != nil {
		if err == domain.ErrNotFound {
			http.Error(w, "Rule not found", http.StatusNotFound)
			h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
			return
		}
		h.logger.Error("failed to update telemetry rule", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(updatedRule); err != nil {
		h.logger.Error("failed to encode rule response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteRule handles DELETE /api/v1/telemetry/rules/{ruleId}
func (h *TelemetryHandler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	ruleID := r.PathValue("ruleId")

	if !isValidUUID(ruleID) {
		http.Error(w, "Invalid rule ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting telemetry rule", "ruleID", ruleID)

	err := h.client.DeleteRule(ctx, ruleID)
	if err != nil {
		if err == domain.ErrNotFound {
			http.Error(w, "Rule not found", http.StatusNotFound)
			h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
			return
		}
		h.logger.Error("failed to delete telemetry rule", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// ========== Telemetry Profile Handlers ==========

// ListProfiles handles GET /api/v1/telemetry/profiles
func (h *TelemetryHandler) ListProfiles(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing telemetry profiles")

	profiles, err := h.client.ListProfiles(ctx)
	if err != nil {
		h.logger.Error("failed to list telemetry profiles", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(profiles); err != nil {
		h.logger.Error("failed to encode profiles response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetProfile handles GET /api/v1/telemetry/profiles/{profileId}
func (h *TelemetryHandler) GetProfile(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	profileID := r.PathValue("profileId")

	if !isValidUUID(profileID) {
		http.Error(w, "Invalid profile ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting telemetry profile", "profileID", profileID)

	profile, err := h.client.GetProfile(ctx, profileID)
	if err != nil {
		if err == domain.ErrNotFound {
			http.Error(w, "Profile not found", http.StatusNotFound)
			h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
			return
		}
		if se, ok := err.(*xconf.HTTPStatusError); ok {
			http.Error(w, se.Body, se.StatusCode)
			h.recordMetrics(r.Method, r.URL.Path, se.StatusCode, start)
			return
		}
		h.logger.Error("failed to get telemetry profile", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(profile); err != nil {
		h.logger.Error("failed to encode profile response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateProfile handles POST /api/v1/telemetry/profiles
func (h *TelemetryHandler) CreateProfile(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var req TelemetryProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate required fields
	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if req.UploadURL == "" {
		http.Error(w, "Upload URL is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if req.UploadProtocol == "" {
		http.Error(w, "Upload protocol is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate URL format: require scheme and host
	if parsed, err := url.Parse(req.UploadURL); err != nil || parsed.Scheme == "" || parsed.Host == "" {
		http.Error(w, "Invalid upload URL format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Create profile object
	profile := &domain.TelemetryProfile{
		ID:              uuid.New().String(),
		Name:            req.Name,
		Description:     req.Description,
		Enabled:         true,
		UploadURL:       req.UploadURL,
		UploadInterval:  req.UploadInterval,
		UploadProtocol:  req.UploadProtocol,
		CompressionType: req.CompressionType,
		RetryPolicy:     req.RetryPolicy,
		Tags:            req.Tags,
		DeviceFilters:   req.DeviceFilters,
		CreatedAt:       time.Now(),
	}

	if req.Enabled != nil {
		profile.Enabled = *req.Enabled
	}
	if req.MaxBufferSize != nil {
		profile.MaxBufferSize = *req.MaxBufferSize
	}

	h.logger.Info("creating telemetry profile", "name", req.Name)

	createdProfile, err := h.client.CreateProfile(ctx, profile)
	if err != nil {
		if se, ok := err.(*xconf.HTTPStatusError); ok {
			h.logger.Warn("telemetry profile creation failed with HTTP error", "status_code", se.StatusCode, "body", se.Body)
			http.Error(w, se.Body, se.StatusCode)
			h.recordMetrics(r.Method, r.URL.Path, se.StatusCode, start)
			return
		}
		h.logger.Error("failed to create telemetry profile", "error", err, "error_type", fmt.Sprintf("%T", err))
		// Return more detailed error message for debugging
		errorMsg := fmt.Sprintf("Service unavailable: %v (type: %T)", err, err)
		http.Error(w, errorMsg, http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdProfile); err != nil {
		h.logger.Error("failed to encode profile response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateProfile handles PUT /api/v1/telemetry/profiles/{profileId}
func (h *TelemetryHandler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	profileID := r.PathValue("profileId")

	if !isValidUUID(profileID) {
		http.Error(w, "Invalid profile ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	var req TelemetryProfileRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate required fields
	if req.Name == "" {
		http.Error(w, "Name is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if req.UploadURL == "" {
		http.Error(w, "Upload URL is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if req.UploadProtocol == "" {
		http.Error(w, "Upload protocol is required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Validate URL format
	if _, err := url.Parse(req.UploadURL); err != nil {
		http.Error(w, "Invalid upload URL format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	// Create profile object
	profile := &domain.TelemetryProfile{
		ID:              profileID,
		Name:            req.Name,
		Description:     req.Description,
		Enabled:         true,
		UploadURL:       req.UploadURL,
		UploadInterval:  req.UploadInterval,
		UploadProtocol:  req.UploadProtocol,
		CompressionType: req.CompressionType,
		RetryPolicy:     req.RetryPolicy,
		Tags:            req.Tags,
		DeviceFilters:   req.DeviceFilters,
		UpdatedAt:       time.Now(),
	}

	if req.Enabled != nil {
		profile.Enabled = *req.Enabled
	}
	if req.MaxBufferSize != nil {
		profile.MaxBufferSize = *req.MaxBufferSize
	}

	h.logger.Info("updating telemetry profile", "profileID", profileID)

	updatedProfile, err := h.client.UpdateProfile(ctx, profileID, profile)
	if err != nil {
		if err == domain.ErrNotFound {
			http.Error(w, "Profile not found", http.StatusNotFound)
			h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
			return
		}
		if se, ok := err.(*xconf.HTTPStatusError); ok {
			http.Error(w, se.Body, se.StatusCode)
			h.recordMetrics(r.Method, r.URL.Path, se.StatusCode, start)
			return
		}
		h.logger.Error("failed to update telemetry profile", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(updatedProfile); err != nil {
		h.logger.Error("failed to encode profile response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteProfile handles DELETE /api/v1/telemetry/profiles/{profileId}
func (h *TelemetryHandler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	profileID := r.PathValue("profileId")

	if !isValidUUID(profileID) {
		http.Error(w, "Invalid profile ID format", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting telemetry profile", "profileID", profileID)

	err := h.client.DeleteProfile(ctx, profileID)
	if err != nil {
		if err == domain.ErrNotFound {
			http.Error(w, "Profile not found", http.StatusNotFound)
			h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
			return
		}
		h.logger.Error("failed to delete telemetry profile", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// ========== Helper Methods ==========

// recordMetrics records request metrics
func (h *TelemetryHandler) recordMetrics(method, path string, statusCode int, start time.Time) {
	duration := time.Since(start).Seconds()

	h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, http.StatusText(statusCode)).Inc()
	h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
}

// ========== In-Memory Telemetry Client (MVP Implementation) ==========

// InMemoryTelemetryClient provides an in-memory implementation for MVP
type InMemoryTelemetryClient struct {
	rules    map[string]*domain.TelemetryRule
	profiles map[string]*domain.TelemetryProfile
	mu       sync.RWMutex
	logger   *slog.Logger
}

// NewInMemoryTelemetryClient creates a new in-memory telemetry client
func NewInMemoryTelemetryClient(logger *slog.Logger) *InMemoryTelemetryClient {
	return &InMemoryTelemetryClient{
		rules:    make(map[string]*domain.TelemetryRule),
		profiles: make(map[string]*domain.TelemetryProfile),
		logger:   logger,
	}
}

// Rules implementation

func (c *InMemoryTelemetryClient) ListRules(ctx context.Context) ([]*domain.TelemetryRule, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	rules := make([]*domain.TelemetryRule, 0, len(c.rules))
	for _, rule := range c.rules {
		rules = append(rules, rule)
	}
	return rules, nil
}

func (c *InMemoryTelemetryClient) GetRule(ctx context.Context, ruleID string) (*domain.TelemetryRule, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	rule, exists := c.rules[ruleID]
	if !exists {
		return nil, domain.ErrNotFound
	}
	return rule, nil
}

func (c *InMemoryTelemetryClient) CreateRule(ctx context.Context, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.rules[rule.ID] = rule
	c.logger.Info("created telemetry rule", "id", rule.ID, "name", rule.Name)
	return rule, nil
}

func (c *InMemoryTelemetryClient) UpdateRule(ctx context.Context, ruleID string, rule *domain.TelemetryRule) (*domain.TelemetryRule, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.rules[ruleID]; !exists {
		return nil, domain.ErrNotFound
	}

	c.rules[ruleID] = rule
	c.logger.Info("updated telemetry rule", "id", ruleID)
	return rule, nil
}

func (c *InMemoryTelemetryClient) DeleteRule(ctx context.Context, ruleID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.rules[ruleID]; !exists {
		return domain.ErrNotFound
	}

	delete(c.rules, ruleID)
	c.logger.Info("deleted telemetry rule", "id", ruleID)
	return nil
}

// Profiles implementation

func (c *InMemoryTelemetryClient) ListProfiles(ctx context.Context) ([]*domain.TelemetryProfile, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	profiles := make([]*domain.TelemetryProfile, 0, len(c.profiles))
	for _, profile := range c.profiles {
		profiles = append(profiles, profile)
	}
	return profiles, nil
}

func (c *InMemoryTelemetryClient) GetProfile(ctx context.Context, profileID string) (*domain.TelemetryProfile, error) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	profile, exists := c.profiles[profileID]
	if !exists {
		return nil, domain.ErrNotFound
	}
	return profile, nil
}

func (c *InMemoryTelemetryClient) CreateProfile(ctx context.Context, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.profiles[profile.ID] = profile
	c.logger.Info("created telemetry profile", "id", profile.ID, "name", profile.Name)
	return profile, nil
}

func (c *InMemoryTelemetryClient) UpdateProfile(ctx context.Context, profileID string, profile *domain.TelemetryProfile) (*domain.TelemetryProfile, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.profiles[profileID]; !exists {
		return nil, domain.ErrNotFound
	}

	c.profiles[profileID] = profile
	c.logger.Info("updated telemetry profile", "id", profileID)
	return profile, nil
}

func (c *InMemoryTelemetryClient) DeleteProfile(ctx context.Context, profileID string) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	if _, exists := c.profiles[profileID]; !exists {
		return domain.ErrNotFound
	}

	delete(c.profiles, profileID)
	c.logger.Info("deleted telemetry profile", "id", profileID)
	return nil
}
