package service

import (
	"context"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"go.uber.org/zap"
)

type WalletService struct {
	repo   *repository.WalletRepo
	logger *zap.Logger
}

func NewWalletService(repo *repository.WalletRepo, logger *zap.Logger) *WalletService {
	return &WalletService{repo: repo, logger: logger}
}

func (s *WalletService) List(ctx context.Context) ([]model.WalletWithBalance, error) {
	return s.repo.GetAllWithBalance(ctx)
}

func (s *WalletService) Create(ctx context.Context, name, color, icon string, initialBalance int64, order int32) (model.Wallet, error) {
	return s.repo.Create(ctx, name, color, icon, initialBalance, order)
}

func (s *WalletService) Update(ctx context.Context, id int64, name, color, icon string, initialBalance int64, order int32) (model.Wallet, error) {
	return s.repo.Update(ctx, id, name, color, icon, initialBalance, order)
}

func (s *WalletService) Archive(ctx context.Context, id int64) error {
	return s.repo.Archive(ctx, id)
}
