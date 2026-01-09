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
