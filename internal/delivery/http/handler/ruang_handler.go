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

type RuangHandler struct {
	ruangUsecase usecase.RuangUsecase
}

func NewRuangHandler(ruangUsecase usecase.RuangUsecase) *RuangHandler {
	return &RuangHandler{ruangUsecase: ruangUsecase}
}

func (h *RuangHandler) Create(c *fiber.Ctx) error {
	var req usecase.CreateRuangRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	r, err := h.ruangUsecase.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrRuangNamaExists) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat ruang ujian", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Ruang ujian berhasil dibuat", r)
}

func (h *RuangHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	search := c.Query("search", "")

	var isActivePtr *bool
	if activeStr := c.Query("is_active", ""); activeStr != "" {
		val := activeStr == "true" || activeStr == "1"
		isActivePtr = &val
	}

	filter := repo.RuangFilter{
		Search:   search,
		IsActive: isActivePtr,
		Page:     page,
		Limit:    limit,
	}

	list, total, err := h.ruangUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar ruang ujian", err.Error())
	}

	return response.Paginated(c, "Daftar ruang ujian", list, page, limit, total)
}

func (h *RuangHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	r, err := h.ruangUsecase.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrRuangNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Ruang ujian tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail ruang ujian", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail ruang ujian", r)
}

func (h *RuangHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req usecase.UpdateRuangRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	r, err := h.ruangUsecase.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, usecase.ErrRuangNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Ruang ujian tidak ditemukan", nil)
		}
		if errors.Is(err, usecase.ErrRuangNamaExists) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui ruang ujian", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Ruang ujian berhasil diperbarui", r)
}

func (h *RuangHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.ruangUsecase.Delete(c.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrRuangNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Ruang ujian tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus ruang ujian", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Ruang ujian berhasil dihapus", nil)
}
