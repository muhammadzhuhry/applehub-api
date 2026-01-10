package ports

import (
	"applehub-api/internal/models"
	"context"
)

type ArticleListFilter struct {
	Page      int
	Limit     int
	Search    string
	SortBy    string
	SortOrder string
}

// Create, Update, Delete, List, Detail, Publish/Unpublish - Admin & Editor
// Get by slug, Get list, Get by id, Get latest article - Public
type ArticleRepository interface {
	CreateArticle(ctx context.Context, article models.Article) error
	FindByID(ctx context.Context, id uint64) (*models.Article, error)
	FindBySlug(ctx context.Context, slug string) (*models.Article, error)
	UpdateArticle(ctx context.Context, article models.Article) error
	DeleteArticle(ctx context.Context, id uint64) error
	ListArticles(ctx context.Context, req ArticleListFilter) ([]models.Article, int, error)
	PublishArticle(ctx context.Context, id uint64) error
	UnpublishArticle(ctx context.Context, id uint64) error
}
