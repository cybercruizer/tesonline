package handler

import (
	"errors"
	"strconv"

	"tesonline/internal/pkg/response"
	"tesonline/internal/pkg/validator"
	repo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type JurusanHandler struct {
	jurusanUsecase usecase.JurusanUsecase
}

func NewJurusanHandler(jurusanUsecase usecase.JurusanUsecase) *JurusanHandler {
	return &JurusanHandler{jurusanUsecase: jurusanUsecase}
}

func (h *JurusanHandler) Create(c *fiber.Ctx) error {
	var req usecase.CreateJurusanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	j, err := h.jurusanUsecase.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrJurusanKodeExists) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat jurusan", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Jurusan berhasil dibuat", j)
}

func (h *JurusanHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	search := c.Query("search", "")

	filter := repo.JurusanFilter{
		Search: search,
		Page:   page,
		Limit:  limit,
	}

	list, total, err := h.jurusanUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar jurusan", err.Error())
	}

	return response.Paginated(c, "Daftar jurusan", list, page, limit, total)
}

func (h *JurusanHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	j, err := h.jurusanUsecase.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrJurusanNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Jurusan tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail jurusan", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail jurusan", j)
}

func (h *JurusanHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req usecase.UpdateJurusanRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	j, err := h.jurusanUsecase.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, usecase.ErrJurusanNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Jurusan tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui jurusan", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Jurusan berhasil diperbarui", j)
}

func (h *JurusanHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.jurusanUsecase.Delete(c.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrJurusanNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Jurusan tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus jurusan", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Jurusan berhasil dihapus", nil)
}
