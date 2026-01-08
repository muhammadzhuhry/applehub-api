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
	admin := api.Group("/admin", middleware.JWTProtected(cfg.JWT.Secret))

	admin.Get("/email/:email", container.UserHandler.GetUserByEmail)
	admin.Post("/register-admin", container.UserHandler.RegisterAdmin)
	admin.Post("/register-editor", container.UserHandler.RegisterEditor)
	admin.Put("/:id", container.UserHandler.UpdateUser)
	admin.Delete("/:id", container.UserHandler.DeleteUser)
	admin.Get("/users", middleware.RequireRole("admin"), container.UserHandler.ListUsers)
	admin.Get("/me", container.UserHandler.GetProfile)

}

// Health check
func healthCheck(c *fiber.Ctx) error {
	return response.Success(c, fiber.Map{
		"version": "1.0.0",
		"service": "AppleHub API",
	}, "Service is running smoothly")
}
