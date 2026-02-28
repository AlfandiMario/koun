package service

import (
	"context"
	"fmt"

	"github.com/AlfandiMario/koun/internal/repository"
	"github.com/AlfandiMario/koun/internal/repository/model"
	"go.uber.org/zap"
)

type CategoryService struct {
	repo   *repository.CategoryRepo
	logger *zap.Logger
}

func NewCategoryService(repo *repository.CategoryRepo, logger *zap.Logger) *CategoryService {
	return &CategoryService{repo: repo, logger: logger}
}

func (s *CategoryService) List(ctx context.Context) ([]model.Category, error) {
	return s.repo.GetAll(ctx)
}

func (s *CategoryService) ListByType(ctx context.Context, catType string) ([]model.Category, error) {
	return s.repo.GetByType(ctx, catType)
}

func (s *CategoryService) Create(ctx context.Context, name, catType, icon string, order int32) (model.Category, error) {
	return s.repo.Create(ctx, name, catType, icon, order)
}

func (s *CategoryService) Update(ctx context.Context, id int64, name, icon string, order int32) (model.Category, error) {
	return s.repo.Update(ctx, id, name, icon, order)
}

func (s *CategoryService) Delete(ctx context.Context, id int64) error {
	count, err := s.repo.CountTxns(ctx, id)
	if err != nil {
		return err
	}
	if count > 0 {
		return fmt.Errorf("cannot delete category: %d transactions reference it", count)
	}
	return s.repo.Delete(ctx, id)
}
