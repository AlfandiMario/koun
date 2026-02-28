package handler

import (
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type DashboardHandler struct {
	svc    *service.DashboardService
	logger *zap.Logger
}

func NewDashboardHandler(svc *service.DashboardService, logger *zap.Logger) *DashboardHandler {
	return &DashboardHandler{svc: svc, logger: logger}
}

func (h *DashboardHandler) GetDashboard(w http.ResponseWriter, r *http.Request) {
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

	data, err := h.svc.Get(r.Context())
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("dashboard_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, data)
}
