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

type MapelHandler struct {
	mapelUsecase usecase.MapelUsecase
}

func NewMapelHandler(mapelUsecase usecase.MapelUsecase) *MapelHandler {
	return &MapelHandler{mapelUsecase: mapelUsecase}
}

func (h *MapelHandler) Create(c *fiber.Ctx) error {
	var req usecase.CreateMapelRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	m, err := h.mapelUsecase.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrMapelKodeExists) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat mata pelajaran", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Mata pelajaran berhasil dibuat", m)
}

func (h *MapelHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	jurusanID := c.Query("jurusan_id", "")
	kelompok := c.Query("kelompok", "")
	search := c.Query("search", "")

	filter := repo.MapelFilter{
		JurusanID: jurusanID,
		Kelompok:  kelompok,
		Search:    search,
		Page:      page,
		Limit:     limit,
	}

	list, total, err := h.mapelUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar mata pelajaran", err.Error())
	}

	return response.Paginated(c, "Daftar mata pelajaran", list, page, limit, total)
}

func (h *MapelHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	m, err := h.mapelUsecase.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrMapelNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Mata pelajaran tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail mata pelajaran", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail mata pelajaran", m)
}

func (h *MapelHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req usecase.UpdateMapelRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	m, err := h.mapelUsecase.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, usecase.ErrMapelNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Mata pelajaran tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui mata pelajaran", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Mata pelajaran berhasil diperbarui", m)
}

func (h *MapelHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.mapelUsecase.Delete(c.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrMapelNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Mata pelajaran tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus mata pelajaran", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Mata pelajaran berhasil dihapus", nil)
}
