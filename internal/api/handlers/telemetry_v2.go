package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"

	"github.com/stepherg/devicemgr/internal/observability"
)

// TelemetryV2Client defines the interface for telemetry V2 operations
type TelemetryV2Client interface {
	// V2 Rules - Enhanced with conditions and advanced features
	ListTelemetryRulesV2(ctx context.Context) (interface{}, error)
	GetTelemetryRuleV2(ctx context.Context, ruleID string) (interface{}, error)
	CreateTelemetryRuleV2(ctx context.Context, rule interface{}) (interface{}, error)
	UpdateTelemetryRuleV2(ctx context.Context, ruleID string, rule interface{}) (interface{}, error)
	DeleteTelemetryRuleV2(ctx context.Context, ruleID string) error

	// V2 Profiles - Enhanced with metrics and batching
	ListTelemetryProfilesV2(ctx context.Context) (interface{}, error)
	GetTelemetryProfileV2(ctx context.Context, profileID string) (interface{}, error)
	CreateTelemetryProfileV2(ctx context.Context, profile interface{}) (interface{}, error)
	UpdateTelemetryProfileV2(ctx context.Context, profileID string, profile interface{}) (interface{}, error)
	DeleteTelemetryProfileV2(ctx context.Context, profileID string) error
}

// TelemetryV2Handler handles telemetry V2 API requests
type TelemetryV2Handler struct {
	client  TelemetryV2Client
	logger  *slog.Logger
	metrics *observability.Metrics
}

// NewTelemetryV2Handler creates a new telemetry V2 handler
func NewTelemetryV2Handler(client TelemetryV2Client, logger *slog.Logger, metrics *observability.Metrics) *TelemetryV2Handler {
	return &TelemetryV2Handler{
		client:  client,
		logger:  logger,
		metrics: metrics,
	}
}

// ========== Telemetry V2 Rule Handlers ==========

// ListRules handles GET /api/v2/telemetry/rules
func (h *TelemetryV2Handler) ListRules(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	rules, err := h.client.ListTelemetryRulesV2(ctx)
	if err != nil {
		h.logger.Error("failed to list telemetry V2 rules", "error", err)
		http.Error(w, fmt.Sprintf("Failed to list telemetry rules: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(rules); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("listed telemetry V2 rules successfully")
}

// GetRule handles GET /api/v2/telemetry/rules/{ruleId}
func (h *TelemetryV2Handler) GetRule(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ruleID := r.PathValue("ruleId")

	if ruleID == "" {
		http.Error(w, "Rule ID is required", http.StatusBadRequest)
		return
	}

	rule, err := h.client.GetTelemetryRuleV2(ctx, ruleID)
	if err != nil {
		h.logger.Error("failed to get telemetry V2 rule", "rule_id", ruleID, "error", err)
		http.Error(w, fmt.Sprintf("Failed to get telemetry rule: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(rule); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("retrieved telemetry V2 rule successfully", "rule_id", ruleID)
}

// CreateRule handles POST /api/v2/telemetry/rules
func (h *TelemetryV2Handler) CreateRule(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var ruleData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&ruleData); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	createdRule, err := h.client.CreateTelemetryRuleV2(ctx, ruleData)
	if err != nil {
		h.logger.Error("failed to create telemetry V2 rule", "error", err)
		http.Error(w, fmt.Sprintf("Failed to create telemetry rule: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdRule); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		return
	}

	h.logger.Info("created telemetry V2 rule successfully")
}

// UpdateRule handles PUT /api/v2/telemetry/rules/{ruleId}
func (h *TelemetryV2Handler) UpdateRule(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ruleID := r.PathValue("ruleId")

	if ruleID == "" {
		http.Error(w, "Rule ID is required", http.StatusBadRequest)
		return
	}

	var ruleData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&ruleData); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	updatedRule, err := h.client.UpdateTelemetryRuleV2(ctx, ruleID, ruleData)
	if err != nil {
		h.logger.Error("failed to update telemetry V2 rule", "rule_id", ruleID, "error", err)
		http.Error(w, fmt.Sprintf("Failed to update telemetry rule: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedRule); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("updated telemetry V2 rule successfully", "rule_id", ruleID)
}

// DeleteRule handles DELETE /api/v2/telemetry/rules/{ruleId}
func (h *TelemetryV2Handler) DeleteRule(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	ruleID := r.PathValue("ruleId")

	if ruleID == "" {
		http.Error(w, "Rule ID is required", http.StatusBadRequest)
		return
	}

	if err := h.client.DeleteTelemetryRuleV2(ctx, ruleID); err != nil {
		h.logger.Error("failed to delete telemetry V2 rule", "rule_id", ruleID, "error", err)
		http.Error(w, fmt.Sprintf("Failed to delete telemetry rule: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.logger.Info("deleted telemetry V2 rule successfully", "rule_id", ruleID)
}

// ========== Telemetry V2 Profile Handlers ==========

// ListProfiles handles GET /api/v2/telemetry/profiles
func (h *TelemetryV2Handler) ListProfiles(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	profiles, err := h.client.ListTelemetryProfilesV2(ctx)
	if err != nil {
		h.logger.Error("failed to list telemetry V2 profiles", "error", err)
		http.Error(w, fmt.Sprintf("Failed to list telemetry profiles: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(profiles); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("listed telemetry V2 profiles successfully")
}

// GetProfile handles GET /api/v2/telemetry/profiles/{profileId}
func (h *TelemetryV2Handler) GetProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	profileID := r.PathValue("profileId")

	if profileID == "" {
		http.Error(w, "Profile ID is required", http.StatusBadRequest)
		return
	}

	profile, err := h.client.GetTelemetryProfileV2(ctx, profileID)
	if err != nil {
		h.logger.Error("failed to get telemetry V2 profile", "profile_id", profileID, "error", err)
		http.Error(w, fmt.Sprintf("Failed to get telemetry profile: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(profile); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("retrieved telemetry V2 profile successfully", "profile_id", profileID)
}

// CreateProfile handles POST /api/v2/telemetry/profiles
func (h *TelemetryV2Handler) CreateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	var profileData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&profileData); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	createdProfile, err := h.client.CreateTelemetryProfileV2(ctx, profileData)
	if err != nil {
		h.logger.Error("failed to create telemetry V2 profile", "error", err)
		http.Error(w, fmt.Sprintf("Failed to create telemetry profile: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(createdProfile); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		return
	}

	h.logger.Info("created telemetry V2 profile successfully")
}

// UpdateProfile handles PUT /api/v2/telemetry/profiles/{profileId}
func (h *TelemetryV2Handler) UpdateProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	profileID := r.PathValue("profileId")

	if profileID == "" {
		http.Error(w, "Profile ID is required", http.StatusBadRequest)
		return
	}

	var profileData map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&profileData); err != nil {
		http.Error(w, fmt.Sprintf("Invalid request body: %v", err), http.StatusBadRequest)
		return
	}

	updatedProfile, err := h.client.UpdateTelemetryProfileV2(ctx, profileID, profileData)
	if err != nil {
		h.logger.Error("failed to update telemetry V2 profile", "profile_id", profileID, "error", err)
		http.Error(w, fmt.Sprintf("Failed to update telemetry profile: %v", err), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(updatedProfile); err != nil {
		h.logger.Error("failed to encode response", "error", err)
		http.Error(w, "Failed to encode response", http.StatusInternalServerError)
		return
	}

	h.logger.Info("updated telemetry V2 profile successfully", "profile_id", profileID)
}

// DeleteProfile handles DELETE /api/v2/telemetry/profiles/{profileId}
func (h *TelemetryV2Handler) DeleteProfile(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	profileID := r.PathValue("profileId")

	if profileID == "" {
		http.Error(w, "Profile ID is required", http.StatusBadRequest)
		return
	}

	if err := h.client.DeleteTelemetryProfileV2(ctx, profileID); err != nil {
		h.logger.Error("failed to delete telemetry V2 profile", "profile_id", profileID, "error", err)
		http.Error(w, fmt.Sprintf("Failed to delete telemetry profile: %v", err), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.logger.Info("deleted telemetry V2 profile successfully", "profile_id", profileID)
}
