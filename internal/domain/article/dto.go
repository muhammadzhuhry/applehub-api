package article

import (
	"applehub-api/internal/domain/category"
	"applehub-api/internal/domain/user"
)

type CreateRequest struct {
	Title      string  `json:"title" validate:"required"`
	Excerpt    string  `json:"excerpt" validate:"required"`
	Content    string  `json:"content" validate:"required"`
	CategoryID *uint64 `json:"category_id" validate:"required"`
}

type UpdateRequest struct {
	Title      string  `json:"title,omitempty"`
	Excerpt    *string `json:"excerpt,omitempty"`
	Content    string  `json:"content,omitempty"`
	CategoryID *uint64 `json:"category_id,omitempty"`
}

type GetListRequest struct {
	Page      int    `query:"page" validate:"omitempty,min=1"`
	Limit     int    `query:"limit" validate:"omitempty,min=1,max=100"`
	Search    string `query:"search" validate:"omitempty"`
	SortBy    string `query:"sort_by" validate:"omitempty,oneof=id title slug createdAt"`
	SortOrder string `query:"sort_order" validate:"omitempty,oneof=asc desc"`
}

type ArticleResponse struct {
	ID          uint64                    `json:"id"`
	Title       string                    `json:"title"`
	Slug        string                    `json:"slug"`
	Excerpt     string                    `json:"excerpt"`
	Content     string                    `json:"content"`
	Category    category.CategoryResponse `json:"category"`
	Author      user.UserResponse         `json:"author"`
	IsPublished bool                      `json:"is_published"`
}
