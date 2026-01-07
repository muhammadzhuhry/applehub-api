package app

import (
	"applehub-api/internal/pkg/apperr"
	"errors"
	"fmt"

	"github.com/gofiber/fiber/v2"
	"github.com/rs/zerolog/log"
)

type ErrorResponse struct {
	Success bool   `json:"success"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

func FiberErrorHandler(c *fiber.Ctx, err error) error {
	// Default
	status := fiber.StatusInternalServerError
	body := ErrorResponse{
		Success: false,
		Code:    "ERROR_500",
		Message: "Internal server error",
	}

	var appErr *apperr.AppError
	if errors.As(err, &appErr) {
		status = appErr.Status
		body = ErrorResponse{
			Success: false,
			Code:    appErr.Code,
			Message: appErr.Message,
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
		body = ErrorResponse{
			Success: false,
			Code:    fmt.Sprintf("ERROR_%d", fiberErr.Code),
			Message: fiberErr.Message,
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
			Str("code", fmt.Sprintf("ERROR_%d", fiberErr.Code)).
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
