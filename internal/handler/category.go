package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type CategoryHandler struct {
	svc    *service.CategoryService
	logger *zap.Logger
}

func NewCategoryHandler(svc *service.CategoryService, logger *zap.Logger) *CategoryHandler {
	return &CategoryHandler{svc: svc, logger: logger}
}

func (h *CategoryHandler) List(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var statusCode int
	defer func() {
		h.logger.Info("request_completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("duration", time.Since(start)),
		)
	}()

	catType := r.URL.Query().Get("type")
	var categories any
	var err error
	if catType != "" {
		categories, err = h.svc.ListByType(r.Context(), catType)
	} else {
		categories, err = h.svc.List(r.Context())
	}

	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("category_list_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, categories)
}

type createCategoryRequest struct {
	Name  string `json:"name"`
	Type  string `json:"type"`
	Icon  string `json:"icon"`
	Order int32  `json:"order"`
}

func (h *CategoryHandler) Create(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var statusCode int
	defer func() {
		h.logger.Info("request_completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("duration", time.Since(start)),
		)
	}()

	var req createCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	cat, err := h.svc.Create(r.Context(), req.Name, req.Type, req.Icon, req.Order)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("category_create_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusCreated
	writeJSON(w, statusCode, cat)
}

type updateCategoryRequest struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Order int32  `json:"order"`
}

func (h *CategoryHandler) Update(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var statusCode int
	defer func() {
		h.logger.Info("request_completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("duration", time.Since(start)),
		)
	}()

	id, err := parseID(r.PathValue("id"))
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid id"})
		return
	}

	var req updateCategoryRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	cat, err := h.svc.Update(r.Context(), id, req.Name, req.Icon, req.Order)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("category_update_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, cat)
}

func (h *CategoryHandler) Delete(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var statusCode int
	defer func() {
		h.logger.Info("request_completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("duration", time.Since(start)),
		)
	}()

	id, err := parseID(r.PathValue("id"))
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid id"})
		return
	}

	if err := h.svc.Delete(r.Context(), id); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, map[string]string{"status": "ok"})
}
