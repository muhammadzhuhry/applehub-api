package app

import "github.com/gofiber/fiber/v2"

func SetupRoutes(app *fiber.App, container *Container) {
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

	// Admin routes
	admin := api.Group("/admin")
	admin.Post("/register-admin", container.UserHandler.RegisterAdmin)
	admin.Post("/register-editor", container.UserHandler.RegisterEditor)
	admin.Put("/update/:id", container.UserHandler.UpdateUser)
	admin.Delete("/delete/:id", container.UserHandler.DeleteUser)

}

// Health check
func healthCheck(c *fiber.Ctx) error {
	return c.JSON(fiber.Map{
		"status":  "ok",
		"version": "1.0.0",
		"service": "AppleHub API",
		"message": "Service is running smoothly",
	})
}
