package handler

import (
	"encoding/json"
	"net/http"
	"strconv"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type TxnHandler struct {
	svc    *service.TxnService
	logger *zap.Logger
}

func NewTxnHandler(svc *service.TxnService, logger *zap.Logger) *TxnHandler {
	return &TxnHandler{svc: svc, logger: logger}
}

type createTxnRequest struct {
	Type        string `json:"type"`
	Amount      int64  `json:"amount"`
	CategoryID  int64  `json:"categoryId"`
	WalletID    int64  `json:"walletId"`
	Date        string `json:"date"`
	Description string `json:"description"`
	Note        string `json:"note"`
}

func (h *TxnHandler) Create(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var statusCode int
	var txnType string
	defer func() {
		h.logger.Info("request_completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("duration", time.Since(start)),
			zap.String("txn_type", txnType),
		)
	}()

	var req createTxnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}
	txnType = req.Type

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid date format, use YYYY-MM-DD"})
		return
	}

	txn, err := h.svc.Create(r.Context(), req.Type, req.Amount, req.CategoryID, req.WalletID, date, req.Description, req.Note)
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusCreated
	writeJSON(w, statusCode, txn)
}

type createTransferRequest struct {
	Amount       int64  `json:"amount"`
	FromWalletID int64  `json:"fromWalletId"`
	ToWalletID   int64  `json:"toWalletId"`
	Date         string `json:"date"`
	Description  string `json:"description"`
	Note         string `json:"note"`
}

func (h *TxnHandler) CreateTransfer(w http.ResponseWriter, r *http.Request) {
	start := time.Now()
	var statusCode int
	defer func() {
		h.logger.Info("request_completed",
			zap.String("method", r.Method),
			zap.String("path", r.URL.Path),
			zap.Int("status", statusCode),
			zap.Duration("duration", time.Since(start)),
			zap.String("txn_type", "transfer"),
		)
	}()

	var req createTransferRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid date format"})
		return
	}

	if err := h.svc.CreateTransfer(r.Context(), req.Amount, req.FromWalletID, req.ToWalletID, date, req.Description, req.Note); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusCreated
	writeJSON(w, statusCode, map[string]string{"status": "ok"})
}

func (h *TxnHandler) List(w http.ResponseWriter, r *http.Request) {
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

	q := r.URL.Query()
	limit := int32(30)
	offset := int32(0)
	if v := q.Get("limit"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			limit = int32(n)
		}
	}
	if v := q.Get("offset"); v != "" {
		if n, err := strconv.Atoi(v); err == nil {
			offset = int32(n)
		}
	}

	var walletID *int64
	if v := q.Get("walletId"); v != "" {
		if n, err := strconv.ParseInt(v, 10, 64); err == nil {
			walletID = &n
		}
	}

	var month *string
	if v := q.Get("month"); v != "" {
		month = &v
	}

	var txnType *string
	if v := q.Get("type"); v != "" {
		txnType = &v
	}

	txns, err := h.svc.List(r.Context(), limit, offset, walletID, month, txnType)
	if err != nil {
		statusCode = http.StatusInternalServerError
		h.logger.Error("txn_list_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": "internal error"})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, txns)
}

type updateTxnRequest struct {
	Type        string `json:"type"`
	Amount      int64  `json:"amount"`
	CategoryID  *int64 `json:"categoryId"`
	WalletID    int64  `json:"walletId"`
	Date        string `json:"date"`
	Description string `json:"description"`
	Note        string `json:"note"`
}

func (h *TxnHandler) Update(w http.ResponseWriter, r *http.Request) {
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

	var req updateTxnRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	date, err := time.Parse("2006-01-02", req.Date)
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid date"})
		return
	}

	txn, err := h.svc.Update(r.Context(), id, req.Type, req.Amount, req.CategoryID, req.WalletID, date, req.Description, req.Note)
	if err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, txn)
}

func (h *TxnHandler) Delete(w http.ResponseWriter, r *http.Request) {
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
		h.logger.Error("txn_delete_error", zap.Error(err))
		writeJSON(w, statusCode, map[string]string{"error": err.Error()})
		return
	}

	statusCode = http.StatusOK
	writeJSON(w, statusCode, map[string]string{"status": "ok"})
}
