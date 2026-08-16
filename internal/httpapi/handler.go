package httpapi

import (
	"encoding/json"
	"net/http"
	"strings"

	"coresample/internal/domain"
	"coresample/internal/service"
)

type Handler struct {
	svc *service.Service
}

func NewHandler(svc *service.Service) *Handler {
	return &Handler{svc: svc}
}

// respondJSON 输出 JSON 响应。
func respondJSON(w http.ResponseWriter, status int, payload interface{}) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	if payload != nil {
		if err := json.NewEncoder(w).Encode(payload); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	}
}

// respondError 输出统一错误格式。
func respondError(w http.ResponseWriter, status int, msg string) {
	respondJSON(w, status, map[string]string{"error": msg})
}

// CreateCoreBox 处理 POST /coreboxes。
func (h *Handler) CreateCoreBox(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var box domain.CoreBox
	if err := json.NewDecoder(r.Body).Decode(&box); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	created, err := h.svc.CreateCoreBox(box)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, created)
}

// SubmitApplication 处理 POST /applications。
func (h *Handler) SubmitApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var app domain.SampleApplication
	if err := json.NewDecoder(r.Body).Decode(&app); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	created, err := h.svc.SubmitApplication(app)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusCreated, created)
}

// ApproveApplication 处理 POST /applications/{id}/approve。
func (h *Handler) ApproveApplication(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/applications/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[1] != "approve" {
		respondError(w, http.StatusNotFound, "not found")
		return
	}
	appID := parts[0]
	record, err := h.svc.ApproveApplication(appID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, record)
}

// ReturnSample 处理 POST /returns。
func (h *Handler) ReturnSample(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	var req struct {
		RecordID       string  `json:"record_id"`
		ReturnedLength float64 `json:"returned_length"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondError(w, http.StatusBadRequest, "invalid request body")
		return
	}
	if err := h.svc.ReturnSample(req.RecordID, req.ReturnedLength); err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]string{"status": "returned"})
}

// GetAvailableIntervals 处理 GET /coreboxes/{id}/available-intervals。
func (h *Handler) GetAvailableIntervals(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		respondError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}
	path := strings.TrimPrefix(r.URL.Path, "/coreboxes/")
	parts := strings.Split(path, "/")
	if len(parts) != 2 || parts[1] != "available-intervals" {
		respondError(w, http.StatusNotFound, "not found")
		return
	}
	boxID := parts[0]
	intervals, err := h.svc.GetAvailableIntervals(boxID)
	if err != nil {
		respondError(w, http.StatusBadRequest, err.Error())
		return
	}
	respondJSON(w, http.StatusOK, map[string]interface{}{"intervals": intervals})
}
