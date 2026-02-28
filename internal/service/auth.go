package service

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"time"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
	"golang.org/x/crypto/bcrypt"
)

const (
	settingPasswordHash = "password_hash"
	settingSessionToken = "session_token"
	sessionDuration     = 30 * 24 * time.Hour
)

type AuthService struct {
	settings      *repository.AppSettingRepo
	sessionSecret string
	logger        *zap.Logger
}

func NewAuthService(settings *repository.AppSettingRepo, sessionSecret string, logger *zap.Logger) *AuthService {
	return &AuthService{settings: settings, sessionSecret: sessionSecret, logger: logger}
}

func (s *AuthService) NeedsSetup(ctx context.Context) bool {
	_, err := s.settings.Get(ctx, settingPasswordHash)
	return errors.Is(err, pgx.ErrNoRows)
}

func (s *AuthService) SetupPassword(ctx context.Context, password string) error {
	if password == "" {
		return fmt.Errorf("password cannot be empty")
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return err
	}
	_, err = s.settings.Upsert(ctx, settingPasswordHash, string(hash))
	return err
}

func (s *AuthService) Login(ctx context.Context, password string) (string, time.Time, error) {
	setting, err := s.settings.Get(ctx, settingPasswordHash)
	if err != nil {
		return "", time.Time{}, fmt.Errorf("no password set, run setup first")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(setting.Value), []byte(password)); err != nil {
		return "", time.Time{}, fmt.Errorf("invalid password")
	}

	token, err := generateToken()
	if err != nil {
		return "", time.Time{}, err
	}

	// Sign the token with HMAC
	signed := s.signToken(token)
	expiry := time.Now().Add(sessionDuration)

	_, err = s.settings.Upsert(ctx, settingSessionToken, signed+"|"+fmt.Sprint(expiry.Unix()))
	if err != nil {
		return "", time.Time{}, err
	}

	return signed, expiry, nil
}

func (s *AuthService) ValidateSession(ctx context.Context, token string) bool {
	setting, err := s.settings.Get(ctx, settingSessionToken)
	if err != nil {
		return false
	}

	// Parse stored "token|expiry"
	var storedToken string
	var expiryUnix int64
	_, err = fmt.Sscanf(setting.Value, "%s", &storedToken)
	if err != nil {
		return false
	}

	// Split by |
	for i := len(setting.Value) - 1; i >= 0; i-- {
		if setting.Value[i] == '|' {
			storedToken = setting.Value[:i]
			fmt.Sscanf(setting.Value[i+1:], "%d", &expiryUnix)
			break
		}
	}

	if storedToken != token {
		return false
	}
	if time.Now().Unix() > expiryUnix {
		return false
	}
	return true
}

func (s *AuthService) Logout(ctx context.Context) error {
	_, err := s.settings.Upsert(ctx, settingSessionToken, "invalidated|0")
	return err
}

func (s *AuthService) signToken(token string) string {
	mac := hmac.New(sha256.New, []byte(s.sessionSecret))
	mac.Write([]byte(token))
	return hex.EncodeToString(mac.Sum(nil))
}

func generateToken() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}
	return hex.EncodeToString(b), nil
}
