package ports

import (
	"applehub-api/internal/models"
	"context"
)

type CategoryListFilter struct {
	Page      int
	Limit     int
	Search    string
	SortBy    string
	SortOrder string
}

// Create, Update, Delete, List, Detail - Admin & Editor
type CategoryRepository interface {
	CreateCategory(ctx context.Context, category models.Category) error
	FindBySlug(ctx context.Context, slug string) (*models.Category, error)
	FindByID(ctx context.Context, id uint64) (*models.Category, error)
	UpdateCategory(ctx context.Context, category models.Category) error
	Delete(ctx context.Context, id uint64) error
	ListCategories(ctx context.Context, req CategoryListFilter) ([]models.Category, int, error)
}
