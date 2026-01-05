package app

import (
	"applehub-api/internal/pkg/apperr"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func FiberErrorHandler(c *fiber.Ctx, err error) error {
	// Default
	status := fiber.StatusInternalServerError
	body := fiber.Map{"message": "Internal server error"}

	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		status = appErr.Status
		body = fiber.Map{
			"success": appErr.Success,
			"code":    appErr.Code,
			"message": appErr.Message,
		}

		return c.Status(status).JSON(body)
	}

	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		status = fiberErr.Code
		body = fiber.Map{
			"success": false,
			"code":    fmt.Sprintf("ERROR_%d", fiberErr.Code),
			"message": fiberErr.Message,
		}

		return c.Status(status).JSON(body)
	}

	// Error Generic
	return c.Status(status).JSON(body)
}
