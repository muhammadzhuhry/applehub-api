package category

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/ports"
	"context"
)

type CategoryService struct {
	repo ports.CategoryRepository
}

func NewCategoryService(repo ports.CategoryRepository) *CategoryService {
	return &CategoryService{
		repo: repo,
	}
}

func (s *CategoryService) CreateCategory(ctx context.Context, category models.Category) error {
	slug := conv.Slugify(category.Name)
	category.Slug = slug
	return s.repo.CreateCategory(ctx, category)
}

func (s *CategoryService) GetByID(ctx context.Context, id uint64) (*models.Category, error) {
	category, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if category == nil {
		return nil, apperr.NotFound
	}
	return category, nil
}

func (s *CategoryService) GetBySlug(ctx context.Context, slug string) (*models.Category, error) {
	category, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	if category == nil {
		return nil, apperr.NotFound
	}
	return category, nil
}

func (s *CategoryService) UpdateCategory(ctx context.Context, category models.Category) error {
	existing, err := s.repo.FindByID(ctx, category.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return apperr.NotFound
	}

	// Apply patch
	if category.Name != "" {
		existing.Name = category.Name
		existing.Slug = conv.Slugify(category.Name)
	}
	if category.Description != nil {
		existing.Description = category.Description
	}
	if category.Color != "" {
		existing.Color = category.Color
	}

	err = s.repo.UpdateCategory(ctx, *existing)
	if err != nil {
		return err
	}

	return nil
}

func (s *CategoryService) DeleteCategory(ctx context.Context, id uint64) error {
	err := s.repo.Delete(ctx, id)
	if err != nil {
		return err
	}

	return nil
}

func (s *CategoryService) ListCategories(ctx context.Context, req ports.CategoryListFilter) ([]models.Category, int, error) {
	if req.Page < 1 {
		req.Page = 1
	}

	if req.Limit < 1 || req.Limit > 100 {
		req.Limit = 10
	}

	if req.SortBy == "" {
		req.SortBy = "created_at"
	}

	if req.SortOrder == "" {
		req.SortOrder = "desc"
	}

	categories, total, err := s.repo.ListCategories(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	return categories, total, nil
}
