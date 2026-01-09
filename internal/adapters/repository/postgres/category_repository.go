package postgres

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/ports"
	"context"
	"errors"

	"gorm.io/gorm"
)

type CategoryRepository struct {
	db *gorm.DB
}

func NewCategoryRepository(postgres *Postgres) ports.CategoryRepository {
	return &CategoryRepository{
		db: postgres.DB,
	}
}

// CreateCategory implements [ports.CategoryRepository].
func (c *CategoryRepository) CreateCategory(ctx context.Context, category models.Category) error {
	err := c.db.WithContext(ctx).Create(&category).Error
	if err != nil {
		return err
	}
	return nil
}

// Delete implements [ports.CategoryRepository].
func (c *CategoryRepository) Delete(ctx context.Context, id uint64) error {
	tx := c.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Category{})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return apperr.NotFound
	}
	return nil
}

// FindByID implements [ports.CategoryRepository].
func (c *CategoryRepository) FindByID(ctx context.Context, id uint64) (*models.Category, error) {
	category := models.Category{}
	err := c.db.WithContext(ctx).Where("id = ?", id).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

// FindBySlug implements [ports.CategoryRepository].
func (c *CategoryRepository) FindBySlug(ctx context.Context, slug string) (*models.Category, error) {
	category := models.Category{}
	err := c.db.WithContext(ctx).Where("slug = ?", slug).First(&category).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &category, nil
}

// ListCategories implements [ports.CategoryRepository].
func (c *CategoryRepository) ListCategories(ctx context.Context, req ports.CategoryListFilter) ([]models.Category, int, error) {
	limit := req.Limit
	page := req.Page
	offset := (page - 1) * limit

	// Whitelist sorting fields
	sortColumns := map[string]string{
		"id":         "id",
		"name":       "name",
		"slug":       "slug",
		"created_at": "created_at",
	}

	sortCol := sortColumns[req.SortBy]
	if req.SortBy == "" {
		sortCol = "created_at"
	}

	order := "DESC"
	if req.SortOrder == "asc" {
		order = "ASC"
	}

	query := c.db.WithContext(ctx).Model(&models.Category{}).
		Select("id", "name", "slug", "description", "color")

	// Search
	if req.Search != "" {
		like := "%" + req.Search + "%"
		query = query.Where("name ILIKE ? OR slug ILIKE ?", like, like)
	}

	// Get total count
	var total int64

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Fetch paginated results
	var categories []models.Category

	if err := query.Order(sortCol + " " + order).Limit(limit).Offset(offset).Find(&categories).Error; err != nil {
		return nil, 0, err
	}

	return categories, int(total), nil
}

// UpdateCategory implements [ports.CategoryRepository].
func (c *CategoryRepository) UpdateCategory(ctx context.Context, category models.Category) error {
	tx := c.db.WithContext(ctx).Where("id = ?", category.ID).Updates(&category)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return apperr.NotFound
	}
	return nil
}
