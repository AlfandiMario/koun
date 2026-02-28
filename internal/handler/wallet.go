package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type WalletHandler struct {
	svc    *service.WalletService
	logger *zap.Logger
}

func NewWalletHandler(svc *service.WalletService, logger *zap.Logger) *WalletHandler {
	return &WalletHandler{svc: svc, logger: logger}
}

func (h *WalletHandler) List(w http.ResponseWriter, r *http.Request) {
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

	wallets, err := h.svc.List(r.Context())
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("wallet_list_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, wallets)
}

type createWalletRequest struct {
	Name           string `json:"name"`
	Color          string `json:"color"`
	Icon           string `json:"icon"`
	InitialBalance int64  `json:"initialBalance"`
	Order          int32  `json:"order"`
}

func (h *WalletHandler) Create(w http.ResponseWriter, r *http.Request) {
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

	var req createWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	wallet, err := h.svc.Create(r.Context(), req.Name, req.Color, req.Icon, req.InitialBalance, req.Order)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("wallet_create_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusCreated
	writeJSON(w, statusCode, wallet)
}

type updateWalletRequest struct {
	Name           string `json:"name"`
	Color          string `json:"color"`
	Icon           string `json:"icon"`
	InitialBalance int64  `json:"initialBalance"`
	Order          int32  `json:"order"`
}

func (h *WalletHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var req updateWalletRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	wallet, err := h.svc.Update(r.Context(), id, req.Name, req.Color, req.Icon, req.InitialBalance, req.Order)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("wallet_update_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, wallet)
}

func (h *WalletHandler) Archive(w http.ResponseWriter, r *http.Request) {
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

	if err := h.svc.Archive(r.Context(), id); err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("wallet_archive_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, map[string]string{"status": "ok"})
}
