package repository

import (
	"context"

	"github.com/AlfandiMario/koun/dbsqlc"
	"github.com/AlfandiMario/koun/internal/repository/model"
)

type AssetRepo struct {
	q *dbsqlc.Queries
}

func NewAssetRepo(q *dbsqlc.Queries) *AssetRepo {
	return &AssetRepo{q: q}
}

func (r *AssetRepo) GetAll(ctx context.Context) ([]model.Asset, error) {
	rows, err := r.q.GetAssets(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]model.Asset, len(rows))
	for i, row := range rows {
		out[i] = toAsset(row)
	}
	return out, nil
}

func (r *AssetRepo) Create(ctx context.Context, name, icon string, value int64, order int32) (model.Asset, error) {
	row, err := r.q.CreateAsset(ctx, dbsqlc.CreateAssetParams{
		AssetName:  name,
		AssetIcon:  icon,
		AssetValue: value,
		AssetOrder: order,
	})
	if err != nil {
		return model.Asset{}, err
	}
	return toAsset(row), nil
}

func (r *AssetRepo) Update(ctx context.Context, id int64, name, icon string, value int64) (model.Asset, error) {
	row, err := r.q.UpdateAsset(ctx, dbsqlc.UpdateAssetParams{
		AssetID:    id,
		AssetName:  name,
		AssetIcon:  icon,
		AssetValue: value,
	})
	if err != nil {
		return model.Asset{}, err
	}
	return toAsset(row), nil
}

func (r *AssetRepo) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteAsset(ctx, id)
}

func (r *AssetRepo) GetTotalValue(ctx context.Context) (int64, error) {
	return r.q.GetTotalAssetValue(ctx)
}

func toAsset(row dbsqlc.Asset) model.Asset {
	return model.Asset{
		ID:        row.AssetID,
		Name:      row.AssetName,
		Icon:      row.AssetIcon,
		Value:     row.AssetValue,
		Order:     row.AssetOrder,
		CreatedAt: row.AssetCreatedAt.Time,
		UpdatedAt: row.AssetUpdatedAt.Time,
	}
}
