package repository

import (
	"context"

	"github.com/AlfandiMario/koun/dbsqlc"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"github.com/jackc/pgx/v5/pgtype"
)

type CategoryRepo struct {
	q *dbsqlc.Queries
}

func NewCategoryRepo(q *dbsqlc.Queries) *CategoryRepo {
	return &CategoryRepo{q: q}
}

func (r *CategoryRepo) GetAll(ctx context.Context) ([]model.Category, error) {
	rows, err := r.q.GetCategories(ctx)
	if err != nil {
		return nil, err
	}
	return toCategories(rows), nil
}

func (r *CategoryRepo) GetByType(ctx context.Context, catType string) ([]model.Category, error) {
	rows, err := r.q.GetCategoriesByType(ctx, catType)
	if err != nil {
		return nil, err
	}
	return toCategories(rows), nil
}

func (r *CategoryRepo) Create(ctx context.Context, name, catType, icon string, order int32) (model.Category, error) {
	row, err := r.q.CreateCategory(ctx, dbsqlc.CreateCategoryParams{
		CategoryName:  name,
		CategoryType:  catType,
		CategoryIcon:  icon,
		CategoryOrder: order,
	})
	if err != nil {
		return model.Category{}, err
	}
	return toCategory(row), nil
}

func (r *CategoryRepo) Update(ctx context.Context, id int64, name, icon string, order int32) (model.Category, error) {
	row, err := r.q.UpdateCategory(ctx, dbsqlc.UpdateCategoryParams{
		CategoryID:    id,
		CategoryName:  name,
		CategoryIcon:  icon,
		CategoryOrder: order,
	})
	if err != nil {
		return model.Category{}, err
	}
	return toCategory(row), nil
}

func (r *CategoryRepo) Delete(ctx context.Context, id int64) error {
	return r.q.DeleteCategory(ctx, id)
}

func (r *CategoryRepo) CountTxns(ctx context.Context, id int64) (int64, error) {
	return r.q.CountTxnsByCategory(ctx, pgtype.Int8{Int64: id, Valid: true})
}

func toCategories(rows []dbsqlc.Category) []model.Category {
	out := make([]model.Category, len(rows))
	for i, row := range rows {
		out[i] = toCategory(row)
	}
	return out
}

func toCategory(row dbsqlc.Category) model.Category {
	return model.Category{
		ID:        row.CategoryID,
		Name:      row.CategoryName,
		Type:      row.CategoryType,
		Icon:      row.CategoryIcon,
		Order:     row.CategoryOrder,
		CreatedAt: row.CategoryCreatedAt.Time,
		UpdatedAt: row.CategoryUpdatedAt.Time,
	}
}
