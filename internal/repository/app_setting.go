package repository

import (
	"context"

	"github.com/AlfandiMario/koun/dbsqlc"
	"github.com/AlfandiMario/koun/internal/repository/model"
)

type AppSettingRepo struct {
	q *dbsqlc.Queries
}

func NewAppSettingRepo(q *dbsqlc.Queries) *AppSettingRepo {
	return &AppSettingRepo{q: q}
}

func (r *AppSettingRepo) Get(ctx context.Context, key string) (model.AppSetting, error) {
	row, err := r.q.GetAppSetting(ctx, key)
	if err != nil {
		return model.AppSetting{}, err
	}
	return model.AppSetting{
		ID:        row.AppSettingID,
		Key:       row.AppSettingKey,
		Value:     row.AppSettingValue,
		CreatedAt: row.AppSettingCreatedAt.Time,
		UpdatedAt: row.AppSettingUpdatedAt.Time,
	}, nil
}

func (r *AppSettingRepo) Upsert(ctx context.Context, key, value string) (model.AppSetting, error) {
	row, err := r.q.UpsertAppSetting(ctx, dbsqlc.UpsertAppSettingParams{
		AppSettingKey:   key,
		AppSettingValue: value,
	})
	if err != nil {
		return model.AppSetting{}, err
	}
	return model.AppSetting{
		ID:        row.AppSettingID,
		Key:       row.AppSettingKey,
		Value:     row.AppSettingValue,
		CreatedAt: row.AppSettingCreatedAt.Time,
		UpdatedAt: row.AppSettingUpdatedAt.Time,
	}, nil
}
