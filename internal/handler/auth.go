package handler

import (
	"encoding/json"
	"net/http"
	"time"

	"github.com/AlfandiMario/koun/internal/service"
	"go.uber.org/zap"
)

type AuthHandler struct {
	svc    *service.AuthService
	logger *zap.Logger
}

func NewAuthHandler(svc *service.AuthService, logger *zap.Logger) *AuthHandler {
	return &AuthHandler{svc: svc, logger: logger}
}

func (h *AuthHandler) LoginPage(w http.ResponseWriter, r *http.Request) {
	// Check if needs setup first
	if h.svc.NeedsSetup(r.Context()) {
		http.Redirect(w, r, "/setup", http.StatusSeeOther)
		return
	}
	http.ServeFile(w, r, "")
}

type loginRequest struct {
	Password string `json:"password"`
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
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

	var req loginRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		statusCode = http.StatusBadRequest
		writeJSON(w, statusCode, map[string]string{"error": "invalid request"})
		return
	}

	token, expiry, err := h.svc.Login(r.Context(), req.Password)
	if err != nil {
		statusCode = http.StatusUnauthorized
		writeJSON(w, statusCode, map[string]string{"error": "invalid password"})
		return
	}

	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    token,
		Path:     "/",
		Expires:  expiry,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})

	statusCode = http.StatusOK
	writeJSON(w, statusCode, map[string]string{"status": "ok"})
}

func (h *AuthHandler) Logout(w http.ResponseWriter, r *http.Request) {
	_ = h.svc.Logout(r.Context())
	http.SetCookie(w, &http.Cookie{
		Name:     "session",
		Value:    "",
		Path:     "/",
		MaxAge:   -1,
		HttpOnly: true,
	})
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

type setupRequest struct {
	Password string `json:"password"`
}

func (h *AuthHandler) Setup(w http.ResponseWriter, r *http.Request) {
	if !h.svc.NeedsSetup(r.Context()) {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "already setup"})
		return
	}

	var req setupRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{"error": "invalid request"})
		return
	}

	if err := h.svc.SetupPassword(r.Context(), req.Password); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": err.Error()})
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

func (h *AuthHandler) NeedsSetup(w http.ResponseWriter, r *http.Request) {
	needs := h.svc.NeedsSetup(r.Context())
	writeJSON(w, http.StatusOK, map[string]bool{"needsSetup": needs})
}
