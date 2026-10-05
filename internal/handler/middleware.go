package handler

import (
	"analytics/internal/entity"
	"context"
	"slices"
	"strings"

	"github.com/gofiber/fiber/v3"
)

const UserContextKey = "authenticated_user"

type AuthTokenVerifier interface {
	VerifyToken(ctx context.Context, token string) (*entity.User, error)
	HasPermission(ctx context.Context, roleName entity.RoleName, perm entity.Permission) (bool, error)
}

func AuthMiddleware(verifier AuthTokenVerifier) fiber.Handler {
	return func(c fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "missing Authorization header",
			})
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "invalid Authorization header format, expected 'Bearer <token>'",
			})
		}

		user, err := verifier.VerifyToken(c.Context(), parts[1])
		if err != nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "unauthorized: " + err.Error(),
			})
		}

		c.Locals(UserContextKey, user)
		return c.Next()
	}
}

func RequirePermission(verifier AuthTokenVerifier, perm entity.Permission) fiber.Handler {
	return func(c fiber.Ctx) error {
		user, ok := c.Locals(UserContextKey).(*entity.User)
		if !ok || user == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "unauthorized",
			})
		}

		allowed, err := verifier.HasPermission(c.Context(), user.Role, perm)
		if err != nil || !allowed {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "forbidden: insufficient permissions",
			})
		}

		return c.Next()
	}
}

func RequireRole(allowedRoles ...entity.RoleName) fiber.Handler {
	return func(c fiber.Ctx) error {
		user, ok := c.Locals(UserContextKey).(*entity.User)
		if !ok || user == nil {
			return c.Status(fiber.StatusUnauthorized).JSON(fiber.Map{
				"error": "unauthorized",
			})
		}

		if !slices.Contains(allowedRoles, user.Role) {
			return c.Status(fiber.StatusForbidden).JSON(fiber.Map{
				"error": "forbidden: role not permitted",
			})
		}

		return c.Next()
	}
}

func CurrentUser(c fiber.Ctx) *entity.User {
	if u, ok := c.Locals(UserContextKey).(*entity.User); ok {
		return u
	}
	return nil
}
