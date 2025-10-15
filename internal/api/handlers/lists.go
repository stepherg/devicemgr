package handlers

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/stepherg/devicemgr/internal/domain"
	"github.com/stepherg/devicemgr/internal/observability"
)

// Client interfaces
type MacListClient interface {
	ListMacLists(rctx any) ([]*domain.MacList, error)
	CreateMacList(rctx any, l *domain.MacList) error
	GetMacList(rctx any, id string) (*domain.MacList, error)
	UpdateMacList(rctx any, l *domain.MacList) error
	DeleteMacList(rctx any, id string) error
	AddMacListEntries(rctx any, id string, entries []string) error
	RemoveMacListEntries(rctx any, id string, entries []string) error
}

type IPGroupClient interface {
	ListIPGroups(rctx any) ([]*domain.IPAddressGroup, error)
	CreateIPGroup(rctx any, g *domain.IPAddressGroup) error
	GetIPGroup(rctx any, id string) (*domain.IPAddressGroup, error)
	UpdateIPGroup(rctx any, g *domain.IPAddressGroup) error
	DeleteIPGroup(rctx any, id string) error
	AddIPGroupEntries(rctx any, id string, entries []string) error
	RemoveIPGroupEntries(rctx any, id string, entries []string) error
}

type ListsHandler struct {
	macClient MacListClient
	ipClient  IPGroupClient
	metrics   *observability.Metrics
}

func NewListsHandler(macClient MacListClient, ipClient IPGroupClient, metrics *observability.Metrics) *ListsHandler {
	return &ListsHandler{macClient: macClient, ipClient: ipClient, metrics: metrics}
}

func (h *ListsHandler) record(method, path string, status int, start time.Time) {
	if h.metrics == nil {
		return
	}
	h.metrics.HTTPRequestsTotal.WithLabelValues(method, path, http.StatusText(status)).Inc()
	h.metrics.HTTPRequestDuration.WithLabelValues(method, path).Observe(time.Since(start).Seconds())
}

// ---- MAC Lists ----
func (h *ListsHandler) ListMac(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	lists, err := h.macClient.ListMacLists(r.Context())
	if err != nil {
		http.Error(w, "Failed to list MAC lists", http.StatusInternalServerError)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(lists)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) CreateMac(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var l domain.MacList
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.macClient.CreateMacList(r.Context(), &l); err != nil {
		http.Error(w, "Failed to create MAC list", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(l)
	h.record(r.Method, r.URL.Path, 201, start)
}

func (h *ListsHandler) GetMac(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	l, err := h.macClient.GetMacList(r.Context(), id)
	if err != nil {
		http.Error(w, "MAC list not found", 404)
		h.record(r.Method, r.URL.Path, 404, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(l)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) UpdateMac(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var l domain.MacList
	if err := json.NewDecoder(r.Body).Decode(&l); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.macClient.UpdateMacList(r.Context(), &l); err != nil {
		http.Error(w, "Failed to update MAC list", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(l)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) DeleteMac(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	if err := h.macClient.DeleteMacList(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete MAC list", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.record(r.Method, r.URL.Path, 204, start)
}

func (h *ListsHandler) AddMacEntries(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	var req domain.ListDataChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.macClient.AddMacListEntries(r.Context(), id, req.Entries); err != nil {
		http.Error(w, "Failed to add MAC entries", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusOK)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) RemoveMacEntries(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	var req domain.ListDataChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.macClient.RemoveMacListEntries(r.Context(), id, req.Entries); err != nil {
		http.Error(w, "Failed to remove MAC entries", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusOK)
	h.record(r.Method, r.URL.Path, 200, start)
}

// ---- IP Groups ----
func (h *ListsHandler) ListIP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	groups, err := h.ipClient.ListIPGroups(r.Context())
	if err != nil {
		http.Error(w, "Failed to list IP groups", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(groups)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) CreateIP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var g domain.IPAddressGroup
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.ipClient.CreateIPGroup(r.Context(), &g); err != nil {
		http.Error(w, "Failed to create IP group", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(g)
	h.record(r.Method, r.URL.Path, 201, start)
}

func (h *ListsHandler) GetIP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	g, err := h.ipClient.GetIPGroup(r.Context(), id)
	if err != nil {
		http.Error(w, "IP group not found", 404)
		h.record(r.Method, r.URL.Path, 404, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) UpdateIP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var g domain.IPAddressGroup
	if err := json.NewDecoder(r.Body).Decode(&g); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.ipClient.UpdateIPGroup(r.Context(), &g); err != nil {
		http.Error(w, "Failed to update IP group", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(g)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) DeleteIP(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	if err := h.ipClient.DeleteIPGroup(r.Context(), id); err != nil {
		http.Error(w, "Failed to delete IP group", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusNoContent)
	h.record(r.Method, r.URL.Path, 204, start)
}

func (h *ListsHandler) AddIPEntries(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	var req domain.ListDataChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.ipClient.AddIPGroupEntries(r.Context(), id, req.Entries); err != nil {
		http.Error(w, "Failed to add IP entries", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusOK)
	h.record(r.Method, r.URL.Path, 200, start)
}

func (h *ListsHandler) RemoveIPEntries(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	id := r.PathValue("id")
	var req domain.ListDataChangeRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "Invalid request body", 400)
		h.record(r.Method, r.URL.Path, 400, start)
		return
	}
	if err := h.ipClient.RemoveIPGroupEntries(r.Context(), id, req.Entries); err != nil {
		http.Error(w, "Failed to remove IP entries", 500)
		h.record(r.Method, r.URL.Path, 500, start)
		return
	}
	w.WriteHeader(http.StatusOK)
	h.record(r.Method, r.URL.Path, 200, start)
}
