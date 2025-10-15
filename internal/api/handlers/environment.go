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

// EnvironmentClient defines the interface for environment operations
type EnvironmentClient interface {
	ListEnvironments(ctx context.Context) ([]*domain.Environment, error)
	GetEnvironment(ctx context.Context, id string) (*domain.Environment, error)
	CreateEnvironment(ctx context.Context, env *domain.Environment) error
	UpdateEnvironment(ctx context.Context, env *domain.Environment) error
	DeleteEnvironment(ctx context.Context, id string) error
}

// EnvironmentHandler handles environment-related HTTP requests
type EnvironmentHandler struct {
	client  EnvironmentClient
	logger  *slog.Logger
	metrics *observability.Metrics
}

// NewEnvironmentHandler creates a new environment handler
func NewEnvironmentHandler(client EnvironmentClient, logger *slog.Logger, metrics *observability.Metrics) *EnvironmentHandler {
	return &EnvironmentHandler{
		client:  client,
		logger:  logger,
		metrics: metrics,
	}
}

// EnvironmentRequest represents the request body for creating/updating environments
type EnvironmentRequest struct {
	ID          string `json:"id"`
	Description string `json:"description"`
}

// ListEnvironments handles GET /api/v1/environments
func (h *EnvironmentHandler) ListEnvironments(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	h.logger.Info("listing environments")

	environments, err := h.client.ListEnvironments(ctx)
	if err != nil {
		h.logger.Error("failed to list environments", "error", err)
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusServiceUnavailable, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(environments); err != nil {
		h.logger.Error("failed to encode environments response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// GetEnvironment handles GET /api/v1/environments/{id}
func (h *EnvironmentHandler) GetEnvironment(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Extract ID from URL path
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Environment ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("getting environment", "id", id)

	environment, err := h.client.GetEnvironment(ctx, id)
	if err != nil {
		h.logger.Error("failed to get environment", "id", id, "error", err)
		http.Error(w, "Environment not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(environment); err != nil {
		h.logger.Error("failed to encode environment response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateEnvironment handles POST /api/v1/environments
func (h *EnvironmentHandler) CreateEnvironment(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var req EnvironmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if req.ID == "" {
		http.Error(w, "Environment ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("creating environment", "id", req.ID)

	environment := &domain.Environment{
		ID:          req.ID,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}

	if err := h.client.CreateEnvironment(ctx, environment); err != nil {
		h.logger.Error("failed to create environment", "error", err)
		http.Error(w, "Failed to create environment", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	if err := json.NewEncoder(w).Encode(environment); err != nil {
		h.logger.Error("failed to encode environment response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// UpdateEnvironment handles PUT /api/v1/environments
func (h *EnvironmentHandler) UpdateEnvironment(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	var req EnvironmentRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		h.logger.Error("invalid request body", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	if req.ID == "" {
		http.Error(w, "Environment ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("updating environment", "id", req.ID)

	environment := &domain.Environment{
		ID:          req.ID,
		Description: req.Description,
		UpdatedAt:   time.Now(),
	}

	if err := h.client.UpdateEnvironment(ctx, environment); err != nil {
		h.logger.Error("failed to update environment", "error", err)
		http.Error(w, "Failed to update environment", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	if err := json.NewEncoder(w).Encode(environment); err != nil {
		h.logger.Error("failed to encode environment response", "error", err)
	}

	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteEnvironment handles DELETE /api/v1/environments/{id}
func (h *EnvironmentHandler) DeleteEnvironment(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	ctx := r.Context()

	// Extract ID from URL path
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "Environment ID required", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}

	h.logger.Info("deleting environment", "id", id)

	if err := h.client.DeleteEnvironment(ctx, id); err != nil {
		h.logger.Error("failed to delete environment", "id", id, "error", err)
		http.Error(w, "Failed to delete environment", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}

	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

func (h *EnvironmentHandler) recordMetrics(method, path string, status int, start time.Time) {
	duration := time.Since(start).Seconds()
	if h.metrics != nil {
		h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, http.StatusText(status)).Inc()
		h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}
