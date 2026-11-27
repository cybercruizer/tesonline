package response

import (
	"math"

	"github.com/gofiber/fiber/v2"
)

type APIResponse struct {
	Success bool        `json:"success"`
	Message string      `json:"message"`
	Data    interface{} `json:"data,omitempty"`
	Errors  interface{} `json:"errors,omitempty"`
}

type PaginationMeta struct {
	CurrentPage int64 `json:"current_page"`
	PerPage     int64 `json:"per_page"`
	TotalItems  int64 `json:"total_items"`
	TotalPages  int64 `json:"total_pages"`
}

type PaginatedData struct {
	Items interface{}    `json:"items"`
	Meta  PaginationMeta `json:"meta"`
}

func Success(c *fiber.Ctx, code int, message string, data interface{}) error {
	return c.Status(code).JSON(APIResponse{
		Success: true,
		Message: message,
		Data:    data,
	})
}

func Paginated(c *fiber.Ctx, message string, items interface{}, page, perPage, total int64) error {
	if perPage <= 0 {
		perPage = 10
	}
	totalPages := int64(math.Ceil(float64(total) / float64(perPage)))

	return c.Status(fiber.StatusOK).JSON(APIResponse{
		Success: true,
		Message: message,
		Data: PaginatedData{
			Items: items,
			Meta: PaginationMeta{
				CurrentPage: page,
				PerPage:     perPage,
				TotalItems:  total,
				TotalPages:  totalPages,
			},
		},
	})
}

func Error(c *fiber.Ctx, code int, message string, errors interface{}) error {
	return c.Status(code).JSON(APIResponse{
		Success: false,
		Message: message,
		Errors:  errors,
	})
}
