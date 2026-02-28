package handler

import (
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type SummaryHandler struct {
	svc    *service.SummaryService
	logger *zap.Logger
}

func NewSummaryHandler(svc *service.SummaryService, logger *zap.Logger) *SummaryHandler {
	return &SummaryHandler{svc: svc, logger: logger}
}

func (h *SummaryHandler) GetMonthlySummary(w http.ResponseWriter, r *http.Request) {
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

	month := r.URL.Query().Get("month")
	if month == "" {
		month = time.Now().Format("2006-01")
	}

	data, err := h.svc.GetMonthlySummary(r.Context(), month)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("summary_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, data)
}
