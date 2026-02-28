package repository

import (
	"context"

	"github.com/AlfandiMario/koun/dbsqlc"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"github.com/jackc/pgx/v5/pgtype"
)

type WalletRepo struct {
	q *dbsqlc.Queries
}

func NewWalletRepo(q *dbsqlc.Queries) *WalletRepo {
	return &WalletRepo{q: q}
}

func (r *WalletRepo) Create(ctx context.Context, name, color, icon string, initialBalance int64, order int32) (model.Wallet, error) {
	row, err := r.q.CreateWallet(ctx, dbsqlc.CreateWalletParams{
		WalletName:           name,
		WalletColor:          color,
		WalletIcon:           icon,
		WalletInitialBalance: initialBalance,
		WalletOrder:          order,
	})
	if err != nil {
		return model.Wallet{}, err
	}
	return toWallet(row), nil
}

func (r *WalletRepo) GetAllWithBalance(ctx context.Context) ([]model.WalletWithBalance, error) {
	rows, err := r.q.GetWalletsWithBalance(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.WalletWithBalance, len(rows))
	for i, row := range rows {
		out[i] = model.WalletWithBalance{
			Wallet: model.Wallet{
				ID:             row.WalletID,
				Name:           row.WalletName,
				Color:          row.WalletColor,
				Icon:           row.WalletIcon,
				InitialBalance: row.WalletInitialBalance,
				Order:          row.WalletOrder,
				IsArchived:     row.WalletIsArchived,
				CreatedAt:      row.WalletCreatedAt.Time,
				UpdatedAt:      row.WalletUpdatedAt.Time,
			},
			Balance: row.Balance,
		}
	}
	return out, nil
}

func (r *WalletRepo) GetTotalBalance(ctx context.Context) (int64, error) {
	return r.q.GetTotalBalance(ctx)
}

func (r *WalletRepo) Update(ctx context.Context, id int64, name, color, icon string, initialBalance int64, order int32) (model.Wallet, error) {
	row, err := r.q.UpdateWallet(ctx, dbsqlc.UpdateWalletParams{
		WalletID:             id,
		WalletName:           name,
		WalletColor:          color,
		WalletIcon:           icon,
		WalletInitialBalance: initialBalance,
		WalletOrder:          order,
	})
	if err != nil {
		return model.Wallet{}, err
	}
	return toWallet(row), nil
}

func (r *WalletRepo) Archive(ctx context.Context, id int64) error {
	return r.q.ArchiveWallet(ctx, id)
}

func toWallet(row dbsqlc.Wallet) model.Wallet {
	return model.Wallet{
		ID:             row.WalletID,
		Name:           row.WalletName,
		Color:          row.WalletColor,
		Icon:           row.WalletIcon,
		InitialBalance: row.WalletInitialBalance,
		Order:          row.WalletOrder,
		IsArchived:     row.WalletIsArchived,
		CreatedAt:      row.WalletCreatedAt.Time,
		UpdatedAt:      row.WalletUpdatedAt.Time,
	}
}

// pgInt8 converts *int64 to pgtype.Int8
func pgInt8(v *int64) pgtype.Int8 {
	if v == nil {
		return pgtype.Int8{}
	}
	return pgtype.Int8{Int64: *v, Valid: true}
}
