package article

import (
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/ports"
	"context"

	"github.com/gofiber/fiber/v2"
)

type ArticleService struct {
	repo          ports.ArticleRepository
	repo_category ports.CategoryRepository
	repo_user     ports.UserRepository
}

func NewArticleService(repo ports.ArticleRepository, repo_category ports.CategoryRepository, repo_user ports.UserRepository) *ArticleService {
	return &ArticleService{
		repo:          repo,
		repo_category: repo_category,
		repo_user:     repo_user,
	}
}

func (s *ArticleService) CreateArticle(ctx context.Context, article models.Article) error {
	slug := conv.Slugify(article.Title)
	article.Slug = slug

	cat, err := s.repo_category.FindByID(ctx, *article.CategoryID)
	if err != nil {
		return err
	}
	if cat == nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid category ID")
	}

	// Check Author
	author, err := s.repo_user.FindByID(ctx, *article.AuthorID)
	if err != nil {
		return err
	}
	if author == nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid author ID")
	}

	return s.repo.CreateArticle(ctx, article)
}

func (s *ArticleService) GetByID(ctx context.Context, id uint64) (*models.Article, error) {
	article, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if article == nil {
		return nil, apperr.NotFound
	}

	return article, nil
}

func (s *ArticleService) GetBySlug(ctx context.Context, slug string) (*models.Article, error) {
	article, err := s.repo.FindBySlug(ctx, slug)
	if err != nil {
		return nil, err
	}

	if article == nil {
		return nil, apperr.NotFound
	}

	return article, nil
}

func (s *ArticleService) UpdateArticle(ctx context.Context, article models.Article) error {
	existing, err := s.repo.FindByID(ctx, article.ID)
	if err != nil {
		return err
	}
	if existing == nil {
		return apperr.NotFound
	}

	// Apply patch
	if article.Title != "" {
		existing.Title = article.Title
		existing.Slug = conv.Slugify(article.Title)
	}
	if article.Excerpt != nil {
		existing.Excerpt = article.Excerpt
	}
	if article.Content != "" {
		existing.Content = article.Content
	}

	if article.CategoryID != nil {
		// Check Catgeory
		cat, err := s.repo_category.FindByID(ctx, *article.CategoryID)
		if err != nil {
			return err
		}
		if cat == nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid category ID")
		}
		existing.CategoryID = article.CategoryID
	}

	if article.AuthorID != nil {
		// Check Author
		author, err := s.repo_user.FindByID(ctx, *article.AuthorID)
		if err != nil {
			return err
		}
		if author == nil {
			return fiber.NewError(fiber.StatusBadRequest, "Invalid author ID")
		}
		existing.AuthorID = article.AuthorID
	}

	err = s.repo.UpdateArticle(ctx, *existing)
	if err != nil {
		return err
	}

	return nil
}

func (s *ArticleService) DeleteArticle(ctx context.Context, id uint64) error {
	err := s.repo.DeleteArticle(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *ArticleService) ListArticles(ctx context.Context, req ports.ArticleListFilter) ([]models.Article, int, error) {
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

	articles, total, err := s.repo.ListArticles(ctx, req)
	if err != nil {
		return nil, 0, err
	}

	return articles, total, nil
}

func (s *ArticleService) PublishArticle(ctx context.Context, id uint64) error {
	err := s.repo.PublishArticle(ctx, id)
	if err != nil {
		return err
	}
	return nil
}

func (s *ArticleService) UnpublishArticle(ctx context.Context, id uint64) error {
	err := s.repo.UnpublishArticle(ctx, id)
	if err != nil {
		return err
	}
	return nil
}
