package postgres

import (
	"applehub-api/internal/models"
	"applehub-api/internal/ports"
	"context"
	"errors"

	"gorm.io/gorm"
)

type ArticleRepository struct {
	db *gorm.DB
}

func NewArticleRepository(postgres *Postgres) ports.ArticleRepository {
	return &ArticleRepository{
		db: postgres.DB,
	}
}

// CreateArticle implements [ports.ArticleRepository].
func (a *ArticleRepository) CreateArticle(ctx context.Context, article models.Article) error {
	err := a.db.WithContext(ctx).Create(&article).Error
	if err != nil {
		return err
	}
	return nil
}

// DeleteArticle implements [ports.ArticleRepository].
func (a *ArticleRepository) DeleteArticle(ctx context.Context, id uint64) error {
	tx := a.db.WithContext(ctx).Where("id = ?", id).Delete(&models.Article{})
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// FindByID implements [ports.ArticleRepository].
func (a *ArticleRepository) FindByID(ctx context.Context, id uint64) (*models.Article, error) {
	article := models.Article{}
	err := a.db.WithContext(ctx).
		Where("id = ?", id).
		Preload("Author").
		Preload("Category").
		First(&article).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &article, nil
}

// FindBySlug implements [ports.ArticleRepository].
func (a *ArticleRepository) FindBySlug(ctx context.Context, slug string) (*models.Article, error) {
	article := models.Article{}
	err := a.db.WithContext(ctx).
		Where("slug = ?", slug).
		Preload("Author").
		Preload("Category").
		First(&article).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &article, nil
}

// ListArticles implements [ports.ArticleRepository].
func (a *ArticleRepository) ListArticles(ctx context.Context, req ports.ArticleListFilter) ([]models.Article, int, error) {
	limit := req.Limit
	page := req.Page
	offset := (page - 1) * limit

	// Whitelist allowed sorting fields
	sortColumns := map[string]string{
		"id":         "id",
		"title":      "title",
		"slug":       "slug",
		"created_at": "created_at",
	}

	sortCol := sortColumns[req.SortBy]
	if sortCol == "" {
		sortCol = "created_at"
	}

	order := "DESC"
	if req.SortOrder == "asc" {
		order = "ASC"
	}

	query := a.db.WithContext(ctx).Model(&models.Article{}).
		Select("id", "title", "slug", "content", "author_id", "category_id", "is_published", "created_at", "updated_at")

	// Search
	if req.Search != "" {
		like := "%" + req.Search + "%"
		query = query.Where("title ILIKE ? OR content ILIKE ?", like, like)
	}

	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	var articles []models.Article

	if err := query.Order(sortCol + " " + order).Limit(limit).
		Offset(offset).
		Preload("Author").
		Preload("Category").
		Find(&articles).Error; err != nil {
		return nil, 0, err
	}

	return articles, int(total), nil
}

// PublishArticle implements [ports.ArticleRepository].
func (a *ArticleRepository) PublishArticle(ctx context.Context, id uint64) error {
	tx := a.db.WithContext(ctx).Model(&models.Article{}).Where("id = ?", id).Update("is_published", true)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UnpublishArticle implements [ports.ArticleRepository].
func (a *ArticleRepository) UnpublishArticle(ctx context.Context, id uint64) error {
	tx := a.db.WithContext(ctx).Model(&models.Article{}).Where("id = ?", id).Update("is_published", false)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}

// UpdateArticle implements [ports.ArticleRepository].
func (a *ArticleRepository) UpdateArticle(ctx context.Context, article models.Article) error {
	tx := a.db.WithContext(ctx).Where("id = ?", article.ID).Updates(&article)
	if tx.Error != nil {
		return tx.Error
	}
	if tx.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}
	return nil
}
