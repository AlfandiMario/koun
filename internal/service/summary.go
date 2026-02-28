package service

import (
	"context"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"go.uber.org/zap"
)

type MonthlySummaryResponse struct {
	Month        string                 `json:"month"`
	TotalIncome  int64                  `json:"totalIncome"`
	TotalExpense int64                  `json:"totalExpense"`
	Net          int64                  `json:"net"`
	ByCategory   []model.CategorySummary `json:"byCategory"`
}

type SummaryService struct {
	txnRepo *repository.TxnRepo
	logger  *zap.Logger
}

func NewSummaryService(txnRepo *repository.TxnRepo, logger *zap.Logger) *SummaryService {
	return &SummaryService{txnRepo: txnRepo, logger: logger}
}

func (s *SummaryService) GetMonthlySummary(ctx context.Context, month string) (MonthlySummaryResponse, error) {
	income, expense, err := s.txnRepo.GetMonthlyTotals(ctx, month)
	if err != nil {
		return MonthlySummaryResponse{}, err
	}

	byCategory, err := s.txnRepo.GetMonthlySummary(ctx, month)
	if err != nil {
		return MonthlySummaryResponse{}, err
	}

	return MonthlySummaryResponse{
		Month:        month,
		TotalIncome:  income,
		TotalExpense: expense,
		Net:          income - expense,
		ByCategory:   byCategory,
	}, nil
}
