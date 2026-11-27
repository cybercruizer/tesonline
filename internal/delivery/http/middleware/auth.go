package middleware

import (
	"strings"

	"tesonline/internal/pkg/jwt"
	"tesonline/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
)

const (
	LocalUserID   = "user_id"
	LocalUsername = "username"
	LocalRole     = "role"
)

func AuthMiddleware(jwtSecret string) fiber.Handler {
	return func(c *fiber.Ctx) error {
		authHeader := c.Get("Authorization")
		if authHeader == "" {
			return response.Error(c, fiber.StatusUnauthorized, "Authorization header tidak ditemukan", nil)
		}

		parts := strings.SplitN(authHeader, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			return response.Error(c, fiber.StatusUnauthorized, "Format token salah (harus 'Bearer <token>')", nil)
		}

		claims, err := jwt.ValidateToken(parts[1], jwtSecret)
		if err != nil {
			return response.Error(c, fiber.StatusUnauthorized, "Token tidak valid atau kedaluwarsa", nil)
		}

		c.Locals(LocalUserID, claims.UserID)
		c.Locals(LocalUsername, claims.Username)
		c.Locals(LocalRole, claims.Role)

		return c.Next()
	}
}
