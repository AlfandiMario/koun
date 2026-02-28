package service

import (
	"context"
	"time"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"go.uber.org/zap"
)

type DashboardResponse struct {
	TotalBalance   int64                     `json:"totalBalance"`
	Wallets        []model.WalletWithBalance `json:"wallets"`
	MonthlyIncome  int64                     `json:"monthlyIncome"`
	MonthlyExpense int64                     `json:"monthlyExpense"`
	MonthlyNet     int64                     `json:"monthlyNet"`
	RecentTxns     []model.TxnRow            `json:"recentTxns"`
}

type DashboardService struct {
	walletRepo *repository.WalletRepo
	txnRepo    *repository.TxnRepo
	logger     *zap.Logger
}

func NewDashboardService(walletRepo *repository.WalletRepo, txnRepo *repository.TxnRepo, logger *zap.Logger) *DashboardService {
	return &DashboardService{walletRepo: walletRepo, txnRepo: txnRepo, logger: logger}
}

func (s *DashboardService) Get(ctx context.Context) (DashboardResponse, error) {
	wallets, err := s.walletRepo.GetAllWithBalance(ctx)
	if err != nil {
		return DashboardResponse{}, err
	}

	totalBalance, err := s.walletRepo.GetTotalBalance(ctx)
	if err != nil {
		return DashboardResponse{}, err
	}

	month := time.Now().Format("2006-01")
	income, expense, err := s.txnRepo.GetMonthlyTotals(ctx, month)
	if err != nil {
		return DashboardResponse{}, err
	}

	recent, err := s.txnRepo.GetRecent(ctx, 15)
	if err != nil {
		return DashboardResponse{}, err
	}

	return DashboardResponse{
		TotalBalance:   totalBalance,
		Wallets:        wallets,
		MonthlyIncome:  income,
		MonthlyExpense: expense,
		MonthlyNet:     income - expense,
		RecentTxns:     recent,
	}, nil
}
