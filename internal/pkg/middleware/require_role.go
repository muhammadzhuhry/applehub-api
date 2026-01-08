package middleware

import (
	"applehub-api/internal/pkg/apperr"
	"applehub-api/internal/pkg/conv"

	"github.com/gofiber/fiber/v2"
	"github.com/golang-jwt/jwt/v5"
)

func RequireRole(required string) fiber.Handler {
	required = conv.ToLowerCase(required)

	return func(c *fiber.Ctx) error {
		raw := c.Locals("user")
		token, ok := raw.(*jwt.Token)

		if !ok || token == nil {
			return apperr.Unauthorized
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return apperr.Unauthorized
		}

		roleAny, ok := claims["role"]
		if !ok {
			return apperr.Forbidden
		}

		role, ok := roleAny.(string)
		if !ok {
			return fiber.NewError(fiber.StatusForbidden, "Forbidden")
		}

		if conv.ToLowerCase(role) != required {
			return apperr.Forbidden
		}

		return c.Next()
	}
}

func RequireAnyRole(roles ...string) fiber.Handler {
	allowed := make(map[string]struct{}, len(roles))
	for _, role := range roles {
		allowed[conv.ToLowerCase(role)] = struct{}{}
	}

	return func(c *fiber.Ctx) error {
		raw := c.Locals("user")
		token, ok := raw.(*jwt.Token)

		if !ok || token == nil {
			return apperr.Unauthorized
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			return apperr.Unauthorized
		}

		roleAny, ok := claims["role"]
		if !ok {
			return apperr.Forbidden
		}

		role, ok := roleAny.(string)
		if !ok {
			return fiber.NewError(fiber.StatusForbidden, "Forbidden")
		}

		if _, ok := allowed[conv.ToLowerCase(role)]; !ok {
			return apperr.Forbidden
		}

		return c.Next()
	}

}
