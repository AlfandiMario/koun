package service

import (
	"context"
	"fmt"
	"time"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

type TxnService struct {
	repo   *repository.TxnRepo
	pool   *pgxpool.Pool
	logger *zap.Logger
}

func NewTxnService(repo *repository.TxnRepo, pool *pgxpool.Pool, logger *zap.Logger) *TxnService {
	return &TxnService{repo: repo, pool: pool, logger: logger}
}

func (s *TxnService) Create(ctx context.Context, txnType string, amount int64, categoryID int64, walletID int64, date time.Time, desc, note string) (model.Txn, error) {
	if amount <= 0 {
		return model.Txn{}, fmt.Errorf("amount must be positive")
	}
	if desc == "" {
		return model.Txn{}, fmt.Errorf("description is required")
	}

	isDebit := txnType == "expense"
	catID := &categoryID
	return s.repo.Create(ctx, txnType, isDebit, amount, desc, note, date, walletID, catID, nil)
}

func (s *TxnService) CreateTransfer(ctx context.Context, amount int64, fromWalletID, toWalletID int64, date time.Time, desc, note string) error {
	if amount <= 0 {
		return fmt.Errorf("amount must be positive")
	}
	if fromWalletID == toWalletID {
		return fmt.Errorf("source and destination wallets must differ")
	}

	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx)

	// Source row (debit)
	source, err := s.repo.Create(ctx, "transfer", true, amount, desc, note, date, fromWalletID, nil, nil)
	if err != nil {
		return err
	}

	// Destination row (credit)
	dest, err := s.repo.Create(ctx, "transfer", false, amount, desc, note, date, toWalletID, nil, &source.ID)
	if err != nil {
		return err
	}

	// Link source to dest
	if err := s.repo.UpdatePairID(ctx, source.ID, dest.ID); err != nil {
		return err
	}

	return tx.Commit(ctx)
}

func (s *TxnService) Update(ctx context.Context, id int64, txnType string, amount int64, categoryID *int64, walletID int64, date time.Time, desc, note string) (model.Txn, error) {
	if amount <= 0 {
		return model.Txn{}, fmt.Errorf("amount must be positive")
	}

	isDebit := txnType == "expense" || txnType == "transfer"
	return s.repo.Update(ctx, id, txnType, isDebit, amount, desc, note, date, walletID, categoryID)
}

func (s *TxnService) Delete(ctx context.Context, id int64) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if existing.Type == "transfer" && existing.TransferPairID != nil {
		tx, err := s.pool.Begin(ctx)
		if err != nil {
			return err
		}
		defer tx.Rollback(ctx)

		if err := s.repo.Delete(ctx, *existing.TransferPairID); err != nil {
			return err
		}
		if err := s.repo.Delete(ctx, id); err != nil {
			return err
		}
		return tx.Commit(ctx)
	}

	return s.repo.Delete(ctx, id)
}

func (s *TxnService) GetByID(ctx context.Context, id int64) (model.TxnRow, error) {
	return s.repo.GetByID(ctx, id)
}

func (s *TxnService) List(ctx context.Context, limit, offset int32, walletID *int64, month, txnType *string) ([]model.TxnRow, error) {
	return s.repo.List(ctx, limit, offset, walletID, month, txnType)
}
