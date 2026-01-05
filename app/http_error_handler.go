package app

import (
	"applehub-api/internal/pkg/apperr"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

func FiberErrorHandler(c *fiber.Ctx, err error) error {
	// Default
	status := fiber.StatusInternalServerError
	body := fiber.Map{
		"success": false,
		"code":    "ERROR_500",
		"message": "Internal server error",
	}

	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		status = appErr.Status
		body = fiber.Map{
			"success": appErr.Success,
			"code":    appErr.Code,
			"message": appErr.Message,
		}

		ev := log.Error()
		if status >= 400 && status < 500 {
			ev = log.Warn()
		}

		ev.
			Err(err).
			Str("path", c.Path()).
			Str("method", c.Method()).
			Int("status", status).
			Str("code", appErr.Code).
			Msg("request failed")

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

		ev := log.Error()
		if status >= 400 && status < 500 {
			ev = log.Warn()
		}

		ev.
			Err(err).
			Str("path", c.Path()).
			Str("method", c.Method()).
			Int("status", status).
			Str("code", appErr.Code).
			Msg("request failed")

		return c.Status(status).JSON(body)
	}

	log.Error().
		Err(err).
		Str("path", c.Path()).
		Str("method", c.Method()).
		Int("status", status).
		Msg("unhandled error")

	// Error Generic
	return c.Status(status).JSON(body)
}
