package service

import (
	"context"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"go.uber.org/zap"
)

type AssetService struct {
	repo       *repository.AssetRepo
	walletRepo *repository.WalletRepo
	logger     *zap.Logger
}

func NewAssetService(repo *repository.AssetRepo, walletRepo *repository.WalletRepo, logger *zap.Logger) *AssetService {
	return &AssetService{repo: repo, walletRepo: walletRepo, logger: logger}
}

func (s *AssetService) List(ctx context.Context) ([]model.Asset, error) {
	return s.repo.GetAll(ctx)
}

func (s *AssetService) Create(ctx context.Context, name, icon string, value int64, order int32) (model.Asset, error) {
	return s.repo.Create(ctx, name, icon, value, order)
}

func (s *AssetService) Update(ctx context.Context, id int64, name, icon string, value int64) (model.Asset, error) {
	return s.repo.Update(ctx, id, name, icon, value)
}

func (s *AssetService) Delete(ctx context.Context, id int64) error {
	return s.repo.Delete(ctx, id)
}

type NetWorthResponse struct {
	TotalCash   int64         `json:"totalCash"`
	TotalAssets int64         `json:"totalAssets"`
	GrandTotal  int64         `json:"grandTotal"`
	Assets      []model.Asset `json:"assets"`
}

func (s *AssetService) GetNetWorth(ctx context.Context) (NetWorthResponse, error) {
	totalCash, err := s.walletRepo.GetTotalBalance(ctx)
	if err != nil {
		return NetWorthResponse{}, err
	}

	assets, err := s.repo.GetAll(ctx)
	if err != nil {
		return NetWorthResponse{}, err
	}

	totalAssets, err := s.repo.GetTotalValue(ctx)
	if err != nil {
		return NetWorthResponse{}, err
	}

	return NetWorthResponse{
		TotalCash:   totalCash,
		TotalAssets: totalAssets,
		GrandTotal:  totalCash + totalAssets,
		Assets:      assets,
	}, nil
}
