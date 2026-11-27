package handler

import (
	"errors"
	"strconv"

	"tesonline/internal/domain"
	"tesonline/internal/pkg/response"
	"tesonline/internal/pkg/validator"
	repo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type UserHandler struct {
	userUsecase usecase.UserUsecase
}

func NewUserHandler(userUsecase usecase.UserUsecase) *UserHandler {
	return &UserHandler{userUsecase: userUsecase}
}

func (h *UserHandler) Create(c *fiber.Ctx) error {
	var req usecase.CreateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	user, err := h.userUsecase.CreateUser(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrUsernameTaken) || errors.Is(err, usecase.ErrInvalidRole) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menambahkan pengguna", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Pengguna berhasil dibuat", user)
}

func (h *UserHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	role := domain.Role(c.Query("role", ""))
	search := c.Query("search", "")

	filter := repo.UserFilter{
		Role:   role,
		Search: search,
		Page:   page,
		Limit:  limit,
	}

	users, total, err := h.userUsecase.GetUsers(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar pengguna", err.Error())
	}

	return response.Paginated(c, "Daftar pengguna", users, page, limit, total)
}

func (h *UserHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	user, err := h.userUsecase.GetUserByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail pengguna", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail pengguna", user)
}

func (h *UserHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req usecase.UpdateUserRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	user, err := h.userUsecase.UpdateUser(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui pengguna", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Pengguna berhasil diperbarui", user)
}

func (h *UserHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.userUsecase.DeleteUser(c.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrUserNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus pengguna", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Pengguna berhasil dihapus", nil)
}

func (h *UserHandler) GetGurus(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	search := c.Query("search", "")

	filter := repo.UserFilter{
		Role:   domain.RoleGuru,
		Search: search,
		Page:   page,
		Limit:  limit,
	}

	users, total, err := h.userUsecase.GetUsers(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar guru", err.Error())
	}

	return response.Paginated(c, "Daftar guru", users, page, limit, total)
}

func (h *UserHandler) GetSiswas(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	search := c.Query("search", "")

	filter := repo.UserFilter{
		Role:   domain.RoleSiswa,
		Search: search,
		Page:   page,
		Limit:  limit,
	}

	users, total, err := h.userUsecase.GetUsers(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar siswa", err.Error())
	}

	return response.Paginated(c, "Daftar siswa", users, page, limit, total)
}
