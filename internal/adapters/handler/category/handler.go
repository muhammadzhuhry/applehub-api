package category

import (
	"applehub-api/internal/adapters/handler/response"
	"applehub-api/internal/domain/category"
	"applehub-api/internal/models"
	"applehub-api/internal/pkg/conv"
	"applehub-api/internal/pkg/validator"
	"applehub-api/internal/ports"

	"github.com/gofiber/fiber/v2"
)

type CategoryHandler struct {
	service category.CategoryService
}

func NewCategoryHandler(service category.CategoryService) *CategoryHandler {
	return &CategoryHandler{
		service: service,
	}
}

func (h *CategoryHandler) CreateCategory(c *fiber.Ctx) error {
	ctx := c.Context()

	req := category.CreateRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	categoryModel := models.Category{
		Name:        req.Name,
		Description: &req.Description,
		Color:       req.Color,
	}

	if err := h.service.CreateCategory(ctx, categoryModel); err != nil {
		return err
	}

	return response.Created(c, nil, "Category created successfully")
}

func (h *CategoryHandler) GetCategoryByID(c *fiber.Ctx) error {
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

	resp := category.CategoryResponse{
		ID:          data.ID,
		Name:        data.Name,
		Slug:        data.Slug,
		Description: *data.Description,
		Color:       data.Color,
	}

	return response.Success(c, resp, "Category fetched successfully")
}

func (h *CategoryHandler) GetCategoryBySlug(c *fiber.Ctx) error {
	ctx := c.Context()
	slug := c.Params("slug")

	if slug == "" {
		return fiber.NewError(fiber.StatusBadRequest, "Slug is required")
	}

	data, err := h.service.GetBySlug(ctx, slug)
	if err != nil {
		return err
	}

	resp := category.CategoryResponse{
		ID:          data.ID,
		Name:        data.Name,
		Slug:        data.Slug,
		Description: *data.Description,
		Color:       data.Color,
	}

	return response.Success(c, resp, "Category fetched successfully")
}

func (h *CategoryHandler) UpdateCategory(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	req := category.UpdateRequest{}
	if err := c.BodyParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid body")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	categoryModel := models.Category{
		ID:          id,
		Name:        req.Name,
		Description: &req.Description,
		Color:       req.Color,
	}

	if err := h.service.UpdateCategory(ctx, categoryModel); err != nil {
		return err
	}

	return response.Success(c, nil, "Category updated successfully")
}

func (h *CategoryHandler) DeleteCategory(c *fiber.Ctx) error {
	ctx := c.Context()
	param := c.Params("id")

	if param == "" {
		return fiber.NewError(fiber.StatusBadRequest, "ID is required")
	}

	id := conv.StringToUint64(param)

	if err := h.service.DeleteCategory(ctx, id); err != nil {
		return err
	}

	return response.Success(c, nil, "Category deleted successfully")
}

func (h *CategoryHandler) ListCategories(c *fiber.Ctx) error {
	ctx := c.Context()

	req := category.GetListRequest{}
	if err := c.QueryParser(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "Invalid query parameters")
	}

	if err := validator.Validate(&req); err != nil {
		return fiber.NewError(fiber.StatusBadRequest, err.Error())
	}

	payload := ports.CategoryListFilter{
		Page:      req.Page,
		Limit:     req.Limit,
		Search:    req.Search,
		SortBy:    req.SortBy,
		SortOrder: req.SortOrder,
	}

	categories, total, err := h.service.ListCategories(ctx, payload)
	if err != nil {
		return err
	}

	resp := []category.CategoryResponse{}
	for _, cat := range categories {
		resp = append(resp, category.CategoryResponse{
			ID:          cat.ID,
			Name:        cat.Name,
			Slug:        cat.Slug,
			Description: *cat.Description,
			Color:       cat.Color,
		})
	}

	return response.Paginated(c, resp, total, req.Page, req.Limit, "Categories fetched successfully")
}
