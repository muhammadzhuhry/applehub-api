package app

import (
	"applehub-api/internal/adapters/handler/response"
	"applehub-api/internal/config"
	"applehub-api/internal/pkg/middleware"

	"github.com/gofiber/fiber/v2"
)

func SetupRoutes(app *fiber.App, container *Container, cfg *config.Config) {
	// API Versioning
	api := app.Group("/api/v1")

	// Public routes
	public := api.Group("/public")
	public.Get("/health", healthCheck)

	// User routes
	user := api.Group("/user")

	user.Post("/register", container.UserHandler.RegisterUser)
	user.Get("/email/:email", container.UserHandler.GetUserByEmail)
	user.Get("/:id", container.UserHandler.GetUserByID)
	user.Post("/login", container.UserHandler.Login)
	user.Get("/me", middleware.JWTProtected(cfg.JWT.Secret), container.UserHandler.GetProfile)

	// Admin routes
	admin := api.Group("/admin",
		middleware.JWTProtected(cfg.JWT.Secret),
		middleware.RequireRole("admin"),
	)

	admin.Get("/email/:email", container.UserHandler.GetUserByEmail)
	admin.Post("/register-admin", container.UserHandler.RegisterAdmin)
	admin.Post("/register-editor", container.UserHandler.RegisterEditor)
	admin.Put("/:id", container.UserHandler.UpdateUser)
	admin.Delete("/:id", container.UserHandler.DeleteUser)
	admin.Get("/users", container.UserHandler.ListUsers)
	admin.Get("/me", container.UserHandler.GetProfile)

	// Category routes
	// Create, Update, Delete, List, Detail - Admin & Editor
	// Get by slug, Get all, Get by id, Get articles by category - Public

	protectedCategory := api.Group("/categories",
		middleware.JWTProtected(cfg.JWT.Secret),
		middleware.RequireAnyRole("admin", "editor"),
	)

	protectedCategory.Get("/", container.CategoryHandler.ListCategories)
	protectedCategory.Post("/", container.CategoryHandler.CreateCategory)
	protectedCategory.Get("/slug/:slug", container.CategoryHandler.GetCategoryBySlug)
	protectedCategory.Get("/:id", container.CategoryHandler.GetCategoryByID)
	protectedCategory.Put("/:id", container.CategoryHandler.UpdateCategory)
	protectedCategory.Delete("/:id", container.CategoryHandler.DeleteCategory)

	publicCategory := public.Group("/categories")

	publicCategory.Get("/slug/:slug", container.CategoryHandler.GetCategoryBySlug)
	publicCategory.Get("/:id", container.CategoryHandler.GetCategoryByID)
	publicCategory.Get("/", container.CategoryHandler.ListCategories)

	// Article routes
	// Create, Update, Delete, List, Detail, Publish/Unpublish - Admin & Editor
	// Get by slug, Get list, Get by id, Get latest article - Public
	protectedArticle := api.Group("/articles",
		middleware.JWTProtected(cfg.JWT.Secret),
		middleware.RequireAnyRole("admin", "editor"),
	)

	protectedArticle.Get("/", container.ArticleHandler.ListArticles)
	protectedArticle.Post("/", container.ArticleHandler.CreateArticle)
	protectedArticle.Get("/slug/:slug", container.ArticleHandler.GetArticleBySlug)
	protectedArticle.Get("/:id", container.ArticleHandler.GetArticleByID)
	protectedArticle.Put("/:id", container.ArticleHandler.UpdateArticle)
	protectedArticle.Delete("/:id", container.ArticleHandler.DeleteArticle)
	protectedArticle.Post("/:id/publish", container.ArticleHandler.PublishArticle)
	protectedArticle.Post("/:id/unpublish", container.ArticleHandler.UnpublishArticle)

}

// Health check
func healthCheck(c *fiber.Ctx) error {
	return response.Success(c, fiber.Map{
		"version": "1.0.0",
		"service": "AppleHub API",
	}, "Service is running smoothly")
}
