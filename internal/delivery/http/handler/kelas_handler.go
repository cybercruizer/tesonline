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

type KelasHandler struct {
	kelasUsecase usecase.KelasUsecase
}

func NewKelasHandler(kelasUsecase usecase.KelasUsecase) *KelasHandler {
	return &KelasHandler{kelasUsecase: kelasUsecase}
}

func (h *KelasHandler) Create(c *fiber.Ctx) error {
	var req usecase.CreateKelasRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	k, err := h.kelasUsecase.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrJurusanNotFound) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat kelas", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Kelas berhasil dibuat", k)
}

func (h *KelasHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	tingkat, _ := strconv.Atoi(c.Query("tingkat", "0"))
	jurusanID := c.Query("jurusan_id", "")
	search := c.Query("search", "")

	filter := repo.KelasFilter{
		JurusanID: jurusanID,
		Tingkat:   tingkat,
		Search:    search,
		Page:      page,
		Limit:     limit,
	}

	list, total, err := h.kelasUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar kelas", err.Error())
	}

	return response.Paginated(c, "Daftar kelas", list, page, limit, total)
}

func (h *KelasHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	k, err := h.kelasUsecase.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrKelasNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Kelas tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail kelas", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail kelas", k)
}

func (h *KelasHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req usecase.UpdateKelasRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	k, err := h.kelasUsecase.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, usecase.ErrKelasNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Kelas tidak ditemukan", nil)
		}
		if errors.Is(err, usecase.ErrJurusanNotFound) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui kelas", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Kelas berhasil diperbarui", k)
}

func (h *KelasHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.kelasUsecase.Delete(c.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrKelasNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Kelas tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus kelas", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Kelas berhasil dihapus", nil)
}
