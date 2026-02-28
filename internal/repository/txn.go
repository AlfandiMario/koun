package repository

import (
	"context"
	"time"

	"github.com/AlfandiMario/koun/dbsqlc"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"github.com/jackc/pgx/v5/pgtype"
)

type TxnRepo struct {
	q *dbsqlc.Queries
}

func NewTxnRepo(q *dbsqlc.Queries) *TxnRepo {
	return &TxnRepo{q: q}
}

func (r *TxnRepo) Create(ctx context.Context, txnType string, isDebit bool, amount int64, desc, note string, date time.Time, walletID int64, categoryID, transferPairID *int64) (model.Txn, error) {
	row, err := r.q.CreateTxn(ctx, dbsqlc.CreateTxnParams{
		TxnType:           txnType,
		TxnIsDebit:        isDebit,
		TxnAmount:         amount,
		TxnDescription:    desc,
		TxnNote:           note,
		TxnDate:           pgtype.Date{Time: date, Valid: true},
		TxnWalletID:       walletID,
		TxnCategoryID:     pgInt8(categoryID),
		TxnTransferPairID: pgInt8(transferPairID),
	})
	if err != nil {
		return model.Txn{}, err
	}
	return toTxn(row), nil
}

func (r *TxnRepo) UpdatePairID(ctx context.Context, id int64, pairID int64) error {
	return r.q.UpdateTxnPairID(ctx, dbsqlc.UpdateTxnPairIDParams{
		TxnID:             id,
		TxnTransferPairID: pgtype.Int8{Int64: pairID, Valid: true},
	})
}

func (r *TxnRepo) GetByID(ctx context.Context, id int64) (model.TxnRow, error) {
	row, err := r.q.GetTxnByID(ctx, id)
	if err != nil {
		return model.TxnRow{}, err
	}
	return toTxnRow(row.TxnID, row.TxnType, row.TxnIsDebit, row.TxnAmount,
		row.TxnDescription, row.TxnNote, row.TxnDate, row.TxnWalletID,
		row.TxnCategoryID, row.TxnTransferPairID, row.TxnCreatedAt, row.TxnUpdatedAt,
		row.CategoryName, row.CategoryIcon, row.WalletName), nil
}

func (r *TxnRepo) List(ctx context.Context, limit, offset int32, walletID *int64, month, txnType *string) ([]model.TxnRow, error) {
	params := dbsqlc.GetTxnsParams{
		Limit:  limit,
		Offset: offset,
	}
	if walletID != nil {
		params.WalletID = pgtype.Int8{Int64: *walletID, Valid: true}
	}
	if month != nil {
		params.Month = pgtype.Text{String: *month, Valid: true}
	}
	if txnType != nil {
		params.TxnType = pgtype.Text{String: *txnType, Valid: true}
	}

	rows, err := r.q.GetTxns(ctx, params)
	if err != nil {
		return nil, err
	}
	out := make([]model.TxnRow, len(rows))
	for i, row := range rows {
		out[i] = toTxnRow(row.TxnID, row.TxnType, row.TxnIsDebit, row.TxnAmount,
			row.TxnDescription, row.TxnNote, row.TxnDate, row.TxnWalletID,
			row.TxnCategoryID, row.TxnTransferPairID, row.TxnCreatedAt, row.TxnUpdatedAt,
			row.CategoryName, row.CategoryIcon, row.WalletName)
	}
	return out, nil
}

func (r *TxnRepo) GetRecent(ctx context.Context, limit int32) ([]model.TxnRow, error) {
	rows, err := r.q.GetRecentTxns(ctx, limit)
	if err != nil {
		return nil, err
	}
	out := make([]model.TxnRow, len(rows))
	for i, row := range rows {
		out[i] = toTxnRow(row.TxnID, row.TxnType, row.TxnIsDebit, row.TxnAmount,
			row.TxnDescription, row.TxnNote, row.TxnDate, row.TxnWalletID,
			row.TxnCategoryID, row.TxnTransferPairID, row.TxnCreatedAt, row.TxnUpdatedAt,
			row.CategoryName, row.CategoryIcon, row.WalletName)
	}
	return out, nil
}

func (r *TxnRepo) Update(ctx context.Context, id int64, txnType string, isDebit bool, amount int64, desc, note string, date time.Time, walletID int64, categoryID *int64) (model.Txn, error) {
	row, err := r.q.UpdateTxn(ctx, dbsqlc.UpdateTxnParams{
		TxnID:          id,
		TxnType:        txnType,
		TxnIsDebit:     isDebit,
		TxnAmount:      amount,
		TxnDescription: desc,
		TxnNote:        note,
		TxnDate:        pgtype.Date{Time: date, Valid: true},
		TxnWalletID:    walletID,
		TxnCategoryID:  pgInt8(categoryID),
	})
	if err != nil {
		return model.Txn{}, err
	}
	return toTxn(row), nil
}

func (r *TxnRepo) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteTxn(ctx, id)
}

func (r *TxnRepo) GetMonthlyTotals(ctx context.Context, month string) (int64, int64, error) {
	row, err := r.q.GetMonthlyTotals(ctx, month)
	if err != nil {
		return 0, 0, err
	}
	return row.TotalIncome, row.TotalExpense, nil
}

func (r *TxnRepo) GetMonthlySummary(ctx context.Context, month string) ([]model.CategorySummary, error) {
	rows, err := r.q.GetMonthlySummary(ctx, month)
	if err != nil {
		return nil, err
	}
	out := make([]model.CategorySummary, len(rows))
	for i, row := range rows {
		out[i] = model.CategorySummary{
			CategoryID:   row.CategoryID,
			CategoryName: row.CategoryName,
			CategoryIcon: row.CategoryIcon,
			Type:         row.TxnType,
			Total:        row.Total,
		}
	}
	return out, nil
}

func toTxn(row dbsqlc.Txn) model.Txn {
	t := model.Txn{
		ID:          row.TxnID,
		Type:        row.TxnType,
		IsDebit:     row.TxnIsDebit,
		Amount:      row.TxnAmount,
		Description: row.TxnDescription,
		Note:        row.TxnNote,
		Date:        row.TxnDate.Time,
		WalletID:    row.TxnWalletID,
		CreatedAt:   row.TxnCreatedAt.Time,
		UpdatedAt:   row.TxnUpdatedAt.Time,
	}
	if row.TxnCategoryID.Valid {
		t.CategoryID = &row.TxnCategoryID.Int64
	}
	if row.TxnTransferPairID.Valid {
		t.TransferPairID = &row.TxnTransferPairID.Int64
	}
	return t
}

func toTxnRow(id int64, txnType string, isDebit bool, amount int64, desc, note string,
	date pgtype.Date, walletID int64, categoryID, transferPairID pgtype.Int8,
	createdAt, updatedAt pgtype.Timestamptz, catName, catIcon pgtype.Text, walletName string) model.TxnRow {

	t := model.TxnRow{
		Txn: model.Txn{
			ID:          id,
			Type:        txnType,
			IsDebit:     isDebit,
			Amount:      amount,
			Description: desc,
			Note:        note,
			Date:        date.Time,
			WalletID:    walletID,
			CreatedAt:   createdAt.Time,
			UpdatedAt:   updatedAt.Time,
		},
		WalletName: walletName,
	}
	if categoryID.Valid {
		t.CategoryID = &categoryID.Int64
	}
	if transferPairID.Valid {
		t.TransferPairID = &transferPairID.Int64
	}
	if catName.Valid {
		t.CategoryName = catName.String
	}
	if catIcon.Valid {
		t.CategoryIcon = catIcon.String
	}
	return t
}
