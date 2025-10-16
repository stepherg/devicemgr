package handlers

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"github.com/stepherg/devicemgr/internal/backend/xconfadmin"
	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// DCMHandler handles HTTP requests for all DCM resources
type DCMHandler struct {
	dcmFormulaClient     DCMFormulaClient
	logUploadClient      LogUploadSettingsClient
	uploadRepoClient     UploadRepositoryClient
	deviceSettingsClient DeviceSettingsClient
	logger               *slog.Logger
	metrics              *observability.Metrics
}

// NewDCMHandler creates a new DCM handler
func NewDCMHandler(
	dcmFormulaClient DCMFormulaClient,
	logUploadClient LogUploadSettingsClient,
	uploadRepoClient UploadRepositoryClient,
	deviceSettingsClient DeviceSettingsClient,
	logger *slog.Logger,
	metrics *observability.Metrics,
) *DCMHandler {
	return &DCMHandler{
		dcmFormulaClient:     dcmFormulaClient,
		logUploadClient:      logUploadClient,
		uploadRepoClient:     uploadRepoClient,
		deviceSettingsClient: deviceSettingsClient,
		logger:               logger,
		metrics:              metrics,
	}
}

func (h *DCMHandler) recordMetrics(method, path string, status int, start time.Time) {
	duration := time.Since(start).Seconds()
	if h.metrics != nil {
		h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, http.StatusText(status)).Inc()
		h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(duration)
	}
}

// mapToDomainUploadSchedule converts a map into a domain.UploadSchedule struct if possible.
func mapToDomainUploadSchedule(m map[string]interface{}) *domain.UploadSchedule {
	if m == nil {
		return nil
	}
	sched := &domain.UploadSchedule{}
	if v, ok := m["type"].(string); ok {
		sched.Type = v
	}
	if v, ok := m["expression"].(string); ok {
		sched.Expression = v
	}
	if v, ok := m["timeWindowMinutes"].(float64); ok { // json numbers decode as float64
		sched.TimeWindowMinutes = int(v)
	}
	if v, ok := m["startDate"].(string); ok && v != "" {
		sched.StartTime = v
	}
	if v, ok := m["endDate"].(string); ok && v != "" {
		sched.EndTime = v
	}
	// Accept alternate keys used by tests
	if sched.StartTime == "" {
		if v, ok := m["start_time"].(string); ok {
			sched.StartTime = v
		}
	}
	if sched.EndTime == "" {
		if v, ok := m["end_time"].(string); ok {
			sched.EndTime = v
		}
	}
	// If nothing meaningful was set, return nil
	if sched.Type == "" && sched.Expression == "" && sched.TimeWindowMinutes == 0 && sched.StartTime == "" && sched.EndTime == "" {
		return nil
	}
	return sched
}

// ==================== DCMFormula Handlers ====================

// ListDCMFormulas handles GET /api/v1/dcm/formulas
func (h *DCMHandler) ListDCMFormulas(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	formulas, err := h.dcmFormulaClient.ListDCMFormulas(r.Context())
	if err != nil {
		h.logger.Error("failed to list dcm formulas", "error", err)
		http.Error(w, "Failed to list DCM formulas", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(formulas)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateDCMFormula handles POST /api/v1/dcm/formulas
func (h *DCMHandler) CreateDCMFormula(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var formula domain.DCMFormula
	if err := json.NewDecoder(r.Body).Decode(&formula); err != nil {
		h.logger.Error("failed to decode dcm formula", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if err := h.dcmFormulaClient.CreateDCMFormula(r.Context(), &formula); err != nil {
		h.logger.Error("failed to create dcm formula", "error", err)
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		http.Error(w, "Failed to create DCM formula: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(formula)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// GetDCMFormula handles GET /api/v1/dcm/formulas/{id}
func (h *DCMHandler) GetDCMFormula(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	formula, err := h.dcmFormulaClient.GetDCMFormula(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get dcm formula", "id", id, "error", err)
		http.Error(w, "DCM formula not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(formula)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// UpdateDCMFormula handles PUT /api/v1/dcm/formulas/{id}
func (h *DCMHandler) UpdateDCMFormula(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	var formula domain.DCMFormula
	if err := json.NewDecoder(r.Body).Decode(&formula); err != nil {
		h.logger.Error("failed to decode dcm formula", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	// Ensure ID is propagated in payload if backend requires it
	formula.ID = id
	if err := h.dcmFormulaClient.UpdateDCMFormula(r.Context(), id, &formula); err != nil {
		h.logger.Error("failed to update dcm formula", "id", id, "error", err)
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		http.Error(w, "Failed to update DCM formula: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(formula)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteDCMFormula handles DELETE /api/v1/dcm/formulas/{id}
func (h *DCMHandler) DeleteDCMFormula(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	if err := h.dcmFormulaClient.DeleteDCMFormula(r.Context(), id); err != nil {
		h.logger.Error("failed to delete dcm formula", "id", id, "error", err)
		http.Error(w, "Failed to delete DCM formula", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// FilterDCMFormulas handles POST /api/v1/dcm/formulas/filter
func (h *DCMHandler) FilterDCMFormulas(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("failed to decode filter", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	formulas, err := h.dcmFormulaClient.FilterDCMFormulas(r.Context(), filter)
	if err != nil {
		h.logger.Error("failed to filter dcm formulas", "error", err)
		http.Error(w, "Failed to filter DCM formulas", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(formulas)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// BulkCreateDCMFormulas handles POST /api/v1/dcm/formulas/bulk
func (h *DCMHandler) BulkCreateDCMFormulas(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var formulas []*domain.DCMFormula
	if err := json.NewDecoder(r.Body).Decode(&formulas); err != nil {
		h.logger.Error("failed to decode dcm formulas", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if err := h.dcmFormulaClient.BulkCreateDCMFormulas(r.Context(), formulas); err != nil {
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to bulk create dcm formulas", "status", status, "error", err)
		http.Error(w, "Failed to bulk create DCM formulas: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(formulas)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// BulkUpdateDCMFormulas handles PUT /api/v1/dcm/formulas/bulk
func (h *DCMHandler) BulkUpdateDCMFormulas(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var formulas []*domain.DCMFormula
	if err := json.NewDecoder(r.Body).Decode(&formulas); err != nil {
		h.logger.Error("failed to decode dcm formulas", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if err := h.dcmFormulaClient.BulkUpdateDCMFormulas(r.Context(), formulas); err != nil {
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to bulk update dcm formulas", "status", status, "error", err)
		http.Error(w, "Failed to bulk update DCM formulas: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(formulas)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ==================== LogUploadSettings Handlers ====================

// ListLogUploadSettings handles GET /api/v1/dcm/logupload
func (h *DCMHandler) ListLogUploadSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	settings, err := h.logUploadClient.ListLogUploadSettings(r.Context())
	if err != nil {
		h.logger.Error("failed to list log upload settings", "error", err)
		http.Error(w, "Failed to list log upload settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(settings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateLogUploadSettings handles POST /api/v1/dcm/logupload
func (h *DCMHandler) CreateLogUploadSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	// Accept either nested uploadRepository or flat uploadRepositoryId
	type logUploadSettingsPayload struct {
		domain.LogUploadSettings
		UploadRepositoryID string                 `json:"uploadRepositoryId"`
		Schedule           map[string]interface{} `json:"schedule"`
	}
	var payload logUploadSettingsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.logger.Error("failed to decode log upload settings", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	// Coalesce uploadRepositoryId into UploadRepository reference if provided
	if payload.UploadRepositoryID != "" && payload.UploadRepository == nil {
		payload.UploadRepository = &domain.UploadRepositoryRef{ID: payload.UploadRepositoryID}
	}
	// Map 'schedule' alias into domain UploadSchedule if provided
	if payload.Schedule != nil && payload.UploadSchedule == nil {
		if sched := mapToDomainUploadSchedule(payload.Schedule); sched != nil {
			payload.UploadSchedule = sched
		}
	}
	if err := h.logUploadClient.CreateLogUploadSettings(r.Context(), &payload.LogUploadSettings); err != nil {
		h.logger.Error("failed to create log upload settings", "error", err)
		http.Error(w, "Failed to create log upload settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(payload.LogUploadSettings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// GetLogUploadSettings handles GET /api/v1/dcm/logupload/{id}
func (h *DCMHandler) GetLogUploadSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	settings, err := h.logUploadClient.GetLogUploadSettings(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get log upload settings", "id", id, "error", err)
		http.Error(w, "Log upload settings not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(settings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// UpdateLogUploadSettings handles PUT /api/v1/dcm/logupload/{id}
func (h *DCMHandler) UpdateLogUploadSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	// Accept either nested uploadRepository or flat uploadRepositoryId
	type logUploadSettingsPayload struct {
		domain.LogUploadSettings
		UploadRepositoryID string                 `json:"uploadRepositoryId"`
		Schedule           map[string]interface{} `json:"schedule"`
	}
	var payload logUploadSettingsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.logger.Error("failed to decode log upload settings", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	// Ensure ID propagation and coalesce uploadRepositoryId
	payload.ID = id
	if payload.UploadRepositoryID != "" && payload.UploadRepository == nil {
		payload.UploadRepository = &domain.UploadRepositoryRef{ID: payload.UploadRepositoryID}
	}
	if payload.Schedule != nil && payload.UploadSchedule == nil {
		if sched := mapToDomainUploadSchedule(payload.Schedule); sched != nil {
			payload.UploadSchedule = sched
		}
	}
	if err := h.logUploadClient.UpdateLogUploadSettings(r.Context(), id, &payload.LogUploadSettings); err != nil {
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to update log upload settings", "id", id, "status", status, "error", err)
		http.Error(w, "Failed to update log upload settings: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(payload.LogUploadSettings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteLogUploadSettings handles DELETE /api/v1/dcm/logupload/{id}
func (h *DCMHandler) DeleteLogUploadSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	if err := h.logUploadClient.DeleteLogUploadSettings(r.Context(), id); err != nil {
		h.logger.Error("failed to delete log upload settings", "id", id, "error", err)
		http.Error(w, "Failed to delete log upload settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// FilterLogUploadSettings handles POST /api/v1/dcm/logupload/filter
func (h *DCMHandler) FilterLogUploadSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("failed to decode filter", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	settings, err := h.logUploadClient.FilterLogUploadSettings(r.Context(), filter)
	if err != nil {
		h.logger.Error("failed to filter log upload settings", "error", err)
		http.Error(w, "Failed to filter log upload settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(settings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ==================== UploadRepository Handlers ====================

// ListUploadRepositories handles GET /api/v1/dcm/uploadrepositories
func (h *DCMHandler) ListUploadRepositories(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	repos, err := h.uploadRepoClient.ListUploadRepositories(r.Context())
	if err != nil {
		h.logger.Error("failed to list upload repositories", "error", err)
		http.Error(w, "Failed to list upload repositories", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(repos)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateUploadRepository handles POST /api/v1/dcm/uploadrepositories
func (h *DCMHandler) CreateUploadRepository(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var repo domain.UploadRepository
	if err := json.NewDecoder(r.Body).Decode(&repo); err != nil {
		h.logger.Error("failed to decode upload repository", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if err := h.uploadRepoClient.CreateUploadRepository(r.Context(), &repo); err != nil {
		status := http.StatusServiceUnavailable
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to create upload repository", "status", status, "error", err)
		http.Error(w, "Failed to create upload repository: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(repo)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// GetUploadRepository handles GET /api/v1/dcm/uploadrepositories/{id}
func (h *DCMHandler) GetUploadRepository(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	repo, err := h.uploadRepoClient.GetUploadRepository(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get upload repository", "id", id, "error", err)
		http.Error(w, "Upload repository not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(repo)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// UpdateUploadRepository handles PUT /api/v1/dcm/uploadrepositories/{id}
func (h *DCMHandler) UpdateUploadRepository(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	var repo domain.UploadRepository
	if err := json.NewDecoder(r.Body).Decode(&repo); err != nil {
		h.logger.Error("failed to decode upload repository", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	// Ensure ID is propagated in payload if backend requires it
	repo.ID = id
	if err := h.uploadRepoClient.UpdateUploadRepository(r.Context(), id, &repo); err != nil {
		status := http.StatusServiceUnavailable
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to update upload repository", "id", id, "status", status, "error", err)
		http.Error(w, "Failed to update upload repository: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(repo)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteUploadRepository handles DELETE /api/v1/dcm/uploadrepositories/{id}
func (h *DCMHandler) DeleteUploadRepository(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	if err := h.uploadRepoClient.DeleteUploadRepository(r.Context(), id); err != nil {
		h.logger.Error("failed to delete upload repository", "id", id, "error", err)
		http.Error(w, "Failed to delete upload repository", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// FilterUploadRepositories handles POST /api/v1/dcm/uploadrepositories/filter
func (h *DCMHandler) FilterUploadRepositories(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("failed to decode filter", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	repos, err := h.uploadRepoClient.FilterUploadRepositories(r.Context(), filter)
	if err != nil {
		h.logger.Error("failed to filter upload repositories", "error", err)
		http.Error(w, "Failed to filter upload repositories", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(repos)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// ==================== DeviceSettings Handlers ====================

// ListDeviceSettings handles GET /api/v1/dcm/devicesettings
func (h *DCMHandler) ListDeviceSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	settings, err := h.deviceSettingsClient.ListDeviceSettings(r.Context())
	if err != nil {
		h.logger.Error("failed to list device settings", "error", err)
		http.Error(w, "Failed to list device settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(settings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// CreateDeviceSettings handles POST /api/v1/dcm/devicesettings
func (h *DCMHandler) CreateDeviceSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	// Accept either nested properties.schedule or a top-level schedule object
	type deviceSettingsPayload struct {
		domain.DeviceSettings
		Schedule map[string]interface{} `json:"schedule"`
	}
	var payload deviceSettingsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.logger.Error("failed to decode device settings", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	if payload.Schedule != nil {
		if payload.Properties == nil {
			payload.Properties = map[string]interface{}{}
		}
		if _, exists := payload.Properties["schedule"]; !exists {
			payload.Properties["schedule"] = payload.Schedule
		}
	}
	if err := h.deviceSettingsClient.CreateDeviceSettings(r.Context(), &payload.DeviceSettings); err != nil {
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to create device settings", "status", status, "error", err)
		http.Error(w, "Failed to create device settings: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(payload.DeviceSettings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusCreated, start)
}

// GetDeviceSettings handles GET /api/v1/dcm/devicesettings/{id}
func (h *DCMHandler) GetDeviceSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	settings, err := h.deviceSettingsClient.GetDeviceSettings(r.Context(), id)
	if err != nil {
		h.logger.Error("failed to get device settings", "id", id, "error", err)
		http.Error(w, "Device settings not found", http.StatusNotFound)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusNotFound, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(settings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// UpdateDeviceSettings handles PUT /api/v1/dcm/devicesettings/{id}
func (h *DCMHandler) UpdateDeviceSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	type deviceSettingsPayload struct {
		domain.DeviceSettings
		Schedule map[string]interface{} `json:"schedule"`
	}
	var payload deviceSettingsPayload
	if err := json.NewDecoder(r.Body).Decode(&payload); err != nil {
		h.logger.Error("failed to decode device settings", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	// Ensure ID propagation
	payload.ID = id
	if payload.Schedule != nil {
		if payload.Properties == nil {
			payload.Properties = map[string]interface{}{}
		}
		if _, exists := payload.Properties["schedule"]; !exists {
			payload.Properties["schedule"] = payload.Schedule
		}
	}
	if err := h.deviceSettingsClient.UpdateDeviceSettings(r.Context(), id, &payload.DeviceSettings); err != nil {
		status := http.StatusInternalServerError
		if he, ok := err.(*xconfadmin.HTTPStatusError); ok {
			status = he.StatusCode
		}
		h.logger.Error("failed to update device settings", "id", id, "status", status, "error", err)
		http.Error(w, "Failed to update device settings: "+err.Error(), status)
		h.recordMetrics(r.Method, r.URL.Path, status, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(payload.DeviceSettings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}

// DeleteDeviceSettings handles DELETE /api/v1/dcm/devicesettings/{id}
func (h *DCMHandler) DeleteDeviceSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	if err := h.deviceSettingsClient.DeleteDeviceSettings(r.Context(), id); err != nil {
		h.logger.Error("failed to delete device settings", "id", id, "error", err)
		http.Error(w, "Failed to delete device settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusNoContent, start)
}

// FilterDeviceSettings handles POST /api/v1/dcm/devicesettings/filter
func (h *DCMHandler) FilterDeviceSettings(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var filter map[string]interface{}
	if err := json.NewDecoder(r.Body).Decode(&filter); err != nil {
		h.logger.Error("failed to decode filter", "error", err)
		http.Error(w, "Invalid request body", http.StatusBadRequest)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusBadRequest, start)
		return
	}
	settings, err := h.deviceSettingsClient.FilterDeviceSettings(r.Context(), filter)
	if err != nil {
		h.logger.Error("failed to filter device settings", "error", err)
		http.Error(w, "Failed to filter device settings", http.StatusInternalServerError)
		h.recordMetrics(r.Method, r.URL.Path, http.StatusInternalServerError, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(settings)
	h.recordMetrics(r.Method, r.URL.Path, http.StatusOK, start)
}
