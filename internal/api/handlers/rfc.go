package handlers

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// RFCHandler handles RFC feature and feature rule operations
type RFCHandler struct {
	featureClient     xconfadmin.RFCFeatureClient
	featureRuleClient xconfadmin.RFCFeatureRuleClient
	logger            *slog.Logger
	metrics           *observability.Metrics
}

// NewRFCHandler creates a new RFCHandler
func NewRFCHandler(
	featureClient xconfadmin.RFCFeatureClient,
	featureRuleClient xconfadmin.RFCFeatureRuleClient,
	logger *slog.Logger,
	metrics *observability.Metrics,
) *RFCHandler {
	return &RFCHandler{
		featureClient:     featureClient,
		featureRuleClient: featureRuleClient,
		logger:            logger,
		metrics:           metrics,
	}
}

// ==================== RFCFeature Handlers ====================

// HandleListRFCFeatures retrieves all RFC features
func (h *RFCHandler) HandleListRFCFeatures(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	features, err := h.featureClient.ListRFCFeatures(ctx)
	if err != nil {
		h.logger.Error("failed to list rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(features)
}

// HandleCreateRFCFeature creates a new RFC feature
func (h *RFCHandler) HandleCreateRFCFeature(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var feature domain.RFCFeature
	if err := json.NewDecoder(r.Body).Decode(&feature); err != nil {
		h.logger.Error("failed to decode rfc feature", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureClient.CreateRFCFeature(ctx, &feature); err != nil {
		h.logger.Error("failed to create rfc feature", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
	w.WriteHeader(http.StatusCreated)
}

// HandleGetRFCFeature retrieves a specific RFC feature by ID
func (h *RFCHandler) HandleGetRFCFeature(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	id := r.PathValue("id")

	feature, err := h.featureClient.GetRFCFeature(ctx, id)
	if err != nil {
		h.logger.Error("failed to get rfc feature", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(feature)
}

// HandleUpdateRFCFeature updates an existing RFC feature
func (h *RFCHandler) HandleUpdateRFCFeature(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	id := r.PathValue("id")

	var feature domain.RFCFeature
	if err := json.NewDecoder(r.Body).Decode(&feature); err != nil {
		h.logger.Error("failed to decode rfc feature", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureClient.UpdateRFCFeature(ctx, id, &feature); err != nil {
		h.logger.Error("failed to update rfc feature", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.WriteHeader(http.StatusOK)
}

// HandleDeleteRFCFeature deletes an RFC feature by ID
func (h *RFCHandler) HandleDeleteRFCFeature(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	id := r.PathValue("id")

	if err := h.featureClient.DeleteRFCFeature(ctx, id); err != nil {
		h.logger.Error("failed to delete rfc feature", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
	w.WriteHeader(http.StatusNoContent)
}

// HandleFilterRFCFeatures retrieves RFC features matching filter criteria
func (h *RFCHandler) HandleFilterRFCFeatures(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("failed to decode filter", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	features, err := h.featureClient.FilterRFCFeatures(ctx, filter)
	if err != nil {
		h.logger.Error("failed to filter rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(features)
}

// HandleBulkCreateRFCFeatures creates multiple RFC features
func (h *RFCHandler) HandleBulkCreateRFCFeatures(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var features []*domain.RFCFeature
	if err := json.NewDecoder(r.Body).Decode(&features); err != nil {
		h.logger.Error("failed to decode rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureClient.BulkCreateRFCFeatures(ctx, features); err != nil {
		h.logger.Error("failed to bulk create rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
	w.WriteHeader(http.StatusCreated)
}

// HandleBulkUpdateRFCFeatures updates multiple RFC features
func (h *RFCHandler) HandleBulkUpdateRFCFeatures(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var features []*domain.RFCFeature
	if err := json.NewDecoder(r.Body).Decode(&features); err != nil {
		h.logger.Error("failed to decode rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureClient.BulkUpdateRFCFeatures(ctx, features); err != nil {
		h.logger.Error("failed to bulk update rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.WriteHeader(http.StatusOK)
}

// HandleTestRFCFeature tests RFC feature matching against device parameters
func (h *RFCHandler) HandleTestRFCFeature(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var params map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		h.logger.Error("failed to decode test params", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	result, err := h.featureClient.TestRFCFeature(ctx, params)
	if err != nil {
		h.logger.Error("failed to test rfc feature", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// HandleExportRFCFeatures exports RFC features
func (h *RFCHandler) HandleExportRFCFeatures(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	data, err := h.featureClient.ExportRFCFeatures(ctx)
	if err != nil {
		h.logger.Error("failed to export rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// HandleImportRFCFeatures imports RFC features
func (h *RFCHandler) HandleImportRFCFeatures(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var data json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		h.logger.Error("failed to decode import data", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureClient.ImportRFCFeatures(ctx, data); err != nil {
		h.logger.Error("failed to import rfc features", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
	w.WriteHeader(http.StatusCreated)
}

// ==================== RFCFeatureRule Handlers ====================

// HandleListRFCFeatureRules retrieves all RFC feature rules
func (h *RFCHandler) HandleListRFCFeatureRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	rules, err := h.featureRuleClient.ListRFCFeatureRules(ctx)
	if err != nil {
		h.logger.Error("failed to list rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rules)
}

// HandleCreateRFCFeatureRule creates a new RFC feature rule
func (h *RFCHandler) HandleCreateRFCFeatureRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rule domain.RFCFeatureRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		h.logger.Error("failed to decode rfc feature rule", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureRuleClient.CreateRFCFeatureRule(ctx, &rule); err != nil {
		h.logger.Error("failed to create rfc feature rule", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
	w.WriteHeader(http.StatusCreated)
}

// HandleGetRFCFeatureRule retrieves a specific RFC feature rule by ID
func (h *RFCHandler) HandleGetRFCFeatureRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	id := r.PathValue("id")

	rule, err := h.featureRuleClient.GetRFCFeatureRule(ctx, id)
	if err != nil {
		h.logger.Error("failed to get rfc feature rule", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rule)
}

// HandleUpdateRFCFeatureRule updates an existing RFC feature rule
func (h *RFCHandler) HandleUpdateRFCFeatureRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	id := r.PathValue("id")

	var rule domain.RFCFeatureRule
	if err := json.NewDecoder(r.Body).Decode(&rule); err != nil {
		h.logger.Error("failed to decode rfc feature rule", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureRuleClient.UpdateRFCFeatureRule(ctx, id, &rule); err != nil {
		h.logger.Error("failed to update rfc feature rule", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.WriteHeader(http.StatusOK)
}

// HandleDeleteRFCFeatureRule deletes an RFC feature rule by ID
func (h *RFCHandler) HandleDeleteRFCFeatureRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()
	id := r.PathValue("id")

	if err := h.featureRuleClient.DeleteRFCFeatureRule(ctx, id); err != nil {
		h.logger.Error("failed to delete rfc feature rule", "id", id, "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
	w.WriteHeader(http.StatusNoContent)
}

// HandleFilterRFCFeatureRules retrieves RFC feature rules matching filter criteria
func (h *RFCHandler) HandleFilterRFCFeatureRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("failed to decode filter", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	rules, err := h.featureRuleClient.FilterRFCFeatureRules(ctx, filter)
	if err != nil {
		h.logger.Error("failed to filter rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(rules)
}

// HandleBulkCreateRFCFeatureRules creates multiple RFC feature rules
func (h *RFCHandler) HandleBulkCreateRFCFeatureRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rules []*domain.RFCFeatureRule
	if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
		h.logger.Error("failed to decode rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureRuleClient.BulkCreateRFCFeatureRules(ctx, rules); err != nil {
		h.logger.Error("failed to bulk create rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
	w.WriteHeader(http.StatusCreated)
}

// HandleBulkUpdateRFCFeatureRules updates multiple RFC feature rules
func (h *RFCHandler) HandleBulkUpdateRFCFeatureRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var rules []*domain.RFCFeatureRule
	if err := json.NewDecoder(r.Body).Decode(&rules); err != nil {
		h.logger.Error("failed to decode rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureRuleClient.BulkUpdateRFCFeatureRules(ctx, rules); err != nil {
		h.logger.Error("failed to bulk update rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.WriteHeader(http.StatusOK)
}

// HandleTestRFCFeatureRule tests RFC feature rule matching against device parameters
func (h *RFCHandler) HandleTestRFCFeatureRule(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var params map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&params); err != nil {
		h.logger.Error("failed to decode test params", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	result, err := h.featureRuleClient.TestRFCFeatureRule(ctx, params)
	if err != nil {
		h.logger.Error("failed to test rfc feature rule", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(result)
}

// HandleExportRFCFeatureRules exports RFC feature rules
func (h *RFCHandler) HandleExportRFCFeatureRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	data, err := h.featureRuleClient.ExportRFCFeatureRules(ctx)
	if err != nil {
		h.logger.Error("failed to export rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

// HandleImportRFCFeatureRules imports RFC feature rules
func (h *RFCHandler) HandleImportRFCFeatureRules(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var data json.RawMessage
	if err := json.NewDecoder(r.Body).Decode(&data); err != nil {
		h.logger.Error("failed to decode import data", "error", err)
		http.Error(w, err.Error(), http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if err := h.featureRuleClient.ImportRFCFeatureRules(ctx, data); err != nil {
		h.logger.Error("failed to import rfc feature rules", "error", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
	w.WriteHeader(http.StatusCreated)
}

// recordMetrics records HTTP metrics for RFC operations
func (h *RFCHandler) recordMetrics(method, path string, status int, start time.Time) {
	duration := time.Since(start).Seconds()
	statusText := http.StatusText(status)
	if statusText == "" {
		statusText = fmt.Sprintf("%d", status)
	}
	h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, statusText).Inc()
	h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
}
