package middleware

import (
	"tesonline/internal/domain"
	"tesonline/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
)

func RequireRoles(allowedRoles ...domain.Role) fiber.Handler {
	return func(c *fiber.Ctx) error {
		roleVal := c.Locals(LocalRole)
		if roleVal == nil {
			return response.Error(c, fiber.StatusForbidden, "Akses ditolak: role tidak terdefinisi", nil)
		}

		userRole := domain.Role(roleVal.(string))

		for _, allowed := range allowedRoles {
			if userRole == allowed {
				return c.Next()
			}
		}

		return response.Error(c, fiber.StatusForbidden, "Akses ditolak: Anda tidak memiliki izin untuk mengakses resource ini", nil)
	}
}
