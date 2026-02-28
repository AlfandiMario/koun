package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type AssetHandler struct {
	svc    *service.AssetService
	logger *zap.Logger
}

func NewAssetHandler(svc *service.AssetService, logger *zap.Logger) *AssetHandler {
	return &AssetHandler{svc: svc, logger: logger}
}

func (h *AssetHandler) List(w http.ResponseWriter, r *http.Request) {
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

	assets, err := h.svc.List(r.Context())
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("asset_list_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, assets)
}

type createAssetRequest struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Value int64  `json:"value"`
	Order int32  `json:"order"`
}

func (h *AssetHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req createAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	asset, err := h.svc.Create(r.Context(), req.Name, req.Icon, req.Value, req.Order)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("asset_create_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusCreated
	writeJSON(w, statusCode, asset)
}

type updateAssetRequest struct {
	Name  string `json:"name"`
	Icon  string `json:"icon"`
	Value int64  `json:"value"`
}

func (h *AssetHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var req updateAssetRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	asset, err := h.svc.Update(r.Context(), id, req.Name, req.Icon, req.Value)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("asset_update_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, asset)
}

func (h *AssetHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		statusCode = http.StatusInternalServerError
		h.logger.Error("asset_delete_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, map[string]string{"status": "ok"})
}

func (h *AssetHandler) GetNetWorth(w http.ResponseWriter, r *http.Request) {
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

	data, err := h.svc.GetNetWorth(r.Context())
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("net_worth_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, data)
}
