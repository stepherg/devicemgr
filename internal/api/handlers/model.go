/**
 * Copyright 2025 Comcast Cable Communications Management, LLC
 *
 * Licensed under the Apache License, Version 2.0 (the "License");
 * you may not use this file except in compliance with the License.
 * You may obtain a copy of the License at
 *
 * http://www.apache.org/licenses/LICENSE-2.0
 *
 * Unless required by applicable law or agreed to in writing, software
 * distributed under the License is distributed on an "AS IS" BASIS,
 * WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
 * See the License for the specific language governing permissions and
 * limitations under the License.
 *
 * SPDX-License-Identifier: Apache-2.0
 */
package handlers

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// ModelClient defines the interface for model operations
type ModelClient interface {
	ListModels(ctx context.Context) ([]*domain.Model, error)
	GetModel(ctx context.Context, id string) (*domain.Model, error)
	CreateModel(ctx context.Context, model *domain.Model) error
	UpdateModel(ctx context.Context, model *domain.Model) error
	DeleteModel(ctx context.Context, id string) error
}

// ModelHandler handles model-related HTTP requests
type ModelHandler struct {
	client  ModelClient
	logger  *slog.Logger
	metrics *observability.Metrics
}

// NewModelHandler creates a new model handler
func NewModelHandler(client ModelClient, logger *slog.Logger, metrics *observability.Metrics) *ModelHandler {
	return &ModelHandler{
		client:  client,
		logger:  logger,
		metrics: metrics,
	}
}

// ModelRequest represents the request body for creating/updating models
type ModelRequest struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

// ListModels handles GET /api/v1/models
func (h *ModelHandler) ListModels(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing models")

	models, err := h.client.ListModels(ctx)
	if err != nil {
		h.logger.Error("failed to list models", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(models); err != nil {
		h.logger.Error("failed to encode models response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetModel handles GET /api/v1/models/{id}
func (h *ModelHandler) GetModel(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Extract ID from URL path
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Model ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting model", "id", id)

	model, err := h.client.GetModel(ctx, id)
	if err != nil {
		h.logger.Error("failed to get model", "id", id, "error", err)
		http.Error(w, "Model not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(model); err != nil {
		h.logger.Error("failed to encode model response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateModel handles POST /api/v1/models
func (h *ModelHandler) CreateModel(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var req ModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if req.ID == "" {
		http.Error(w, "Model ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("creating model", "id", req.ID)

	model := &domain.Model{
		ID:          req.ID,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}

	if err := h.client.CreateModel(ctx, model); err != nil {
		h.logger.Error("failed to create model", "error", err)
		http.Error(w, "Failed to create model", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(model); err != nil {
		h.logger.Error("failed to encode model response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateModel handles PUT /api/v1/models
func (h *ModelHandler) UpdateModel(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var req ModelRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if req.ID == "" {
		http.Error(w, "Model ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("updating model", "id", req.ID)

	model := &domain.Model{
		ID:          req.ID,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}

	if err := h.client.UpdateModel(ctx, model); err != nil {
		h.logger.Error("failed to update model", "error", err)
		http.Error(w, "Failed to update model", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(model); err != nil {
		h.logger.Error("failed to encode model response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteModel handles DELETE /api/v1/models/{id}
func (h *ModelHandler) DeleteModel(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Extract ID from URL path
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Model ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting model", "id", id)

	if err := h.client.DeleteModel(ctx, id); err != nil {
		h.logger.Error("failed to delete model", "id", id, "error", err)
		http.Error(w, "Failed to delete model", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

func (h *ModelHandler) recordMetrics(method, path string, status int, start time.Time) {
	duration := time.Since(start).Seconds()
	if h.metrics != nil {
		h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, http.StatusText(status)).Inc()
		h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}
