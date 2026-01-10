package article

import (
	"applehub-api/internal/adapters/handler/response"
	"applehub-api/internal/domain/article"
	"applehub-api/internal/domain/category"
	"applehub-api/internal/domain/user"
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/pkg/validator"
	"applehub-api/internal/ports"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

type ArticleHandler struct {
	service article.ArticleService
}

func NewArticleHandler(service article.ArticleService) *ArticleHandler {
	return &ArticleHandler{
		service: service,
	}
}

func (h *ArticleHandler) CreateArticle(c *fiber.Ctx) error {
	ctx := c.Context()

	req := article.CreateRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	// Get Author ID from JWT claims
	claims := c.Locals("user").(*jwt.Token).Claims.(jwt.MapClaims)
	authorID := uint64(claims["id"].(float64))

	articleModel := models.Article{
		Title:      req.Title,
		Excerpt:    &req.Excerpt,
		Content:    req.Content,
		CategoryID: req.CategoryID,
		AuthorID:   &authorID,
	}

	if err := h.service.CreateArticle(ctx, articleModel); err != nil {
		return err
	}

	return response.Created(c, nil, "Article created successfully")
}

func (h *ArticleHandler) GetArticleByID(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	data, err := h.service.GetByID(ctx, id)
	if err != nil {
		return err
	}

	resp := article.ArticleResponse{
		ID:      data.ID,
		Title:   data.Title,
		Slug:    data.Slug,
		Excerpt: *data.Excerpt,
		Content: data.Content,
		Category: category.CategoryResponse{
			ID:   data.Category.ID,
			Name: data.Category.Name,
			Slug: data.Category.Slug,
		},
		Author: user.UserResponse{
			ID:   data.Author.ID,
			Name: data.Author.Name,
			Role: data.Author.Role,
		},
		IsPublished: data.IsPublished,
	}

	return response.Success(c, resp, "Article fetched successfully")
}

func (h *ArticleHandler) GetArticleBySlug(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("slug")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Slug is required")
	}

	slug := param

	data, err := h.service.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}

	resp := article.ArticleResponse{
		ID:      data.ID,
		Title:   data.Title,
		Slug:    data.Slug,
		Excerpt: *data.Excerpt,
		Content: data.Content,
		Category: category.CategoryResponse{
			ID:   data.Category.ID,
			Name: data.Category.Name,
			Slug: data.Category.Slug,
		},
		Author: user.UserResponse{
			ID:   data.Author.ID,
			Name: data.Author.Name,
			Role: data.Author.Role,
		},
		IsPublished: data.IsPublished,
	}

	return response.Success(c, resp, "Article fetched successfully")
}

func (h *ArticleHandler) UpdateArticle(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	req := article.UpdateRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	articleModel := models.Article{
		ID:         id,
		Title:      req.Title,
		Excerpt:    req.Excerpt,
		Content:    req.Content,
		CategoryID: req.CategoryID,
	}

	if err := h.service.UpdateArticle(ctx, articleModel); err != nil {
		return err
	}

	return response.Success(c, nil, "Article updated successfully")
}

func (h *ArticleHandler) DeleteArticle(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	if err := h.service.DeleteArticle(ctx, id); err != nil {
		return err
	}

	return response.Success(c, nil, "Article deleted successfully")
}

func (h *ArticleHandler) ListArticles(c *fiber.Ctx) error {
	ctx := c.Context()

	req := article.GetListRequest{}
	if err := c.QueryParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid query parameters")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	filter := ports.ArticleListFilter{
		Page:      req.Page,
		Limit:     req.Limit,
		Search:    req.Search,
		SortBy:    req.SortBy,
		SortOrder: req.SortOrder,
	}

	articles, total, err := h.service.ListArticles(ctx, filter)
	if err != nil {
		return err
	}

	var resp []article.ArticleResponse
	for _, data := range articles {
		resp = append(resp, article.ArticleResponse{
			ID:      data.ID,
			Title:   data.Title,
			Slug:    data.Slug,
			Excerpt: *data.Excerpt,
			Content: data.Content,
			Category: category.CategoryResponse{
				ID:   data.Category.ID,
				Name: data.Category.Name,
				Slug: data.Category.Slug,
			},
			Author: user.UserResponse{
				ID:   data.Author.ID,
				Name: data.Author.Name,
				Role: data.Author.Role,
			},
			IsPublished: data.IsPublished,
		})
	}

	return response.Paginated(c, resp, total, req.Page, req.Limit, "Articles fetched successfully")
}

func (h *ArticleHandler) PublishArticle(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	if err := h.service.PublishArticle(ctx, id); err != nil {
		return err
	}

	return response.Success(c, nil, "Article published successfully")
}

func (h *ArticleHandler) UnpublishArticle(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	if err := h.service.UnpublishArticle(ctx, id); err != nil {
		return err
	}

	return response.Success(c, nil, "Article unpublished successfully")
}
