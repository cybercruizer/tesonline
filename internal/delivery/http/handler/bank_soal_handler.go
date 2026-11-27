package handler

import (
	"errors"
	"strconv"

	"tesonline/internal/delivery/http/middleware"
	"tesonline/internal/pkg/response"
	"tesonline/internal/pkg/validator"
	repo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type BankSoalHandler struct {
	bankSoalUsecase usecase.BankSoalUsecase
}

func NewBankSoalHandler(bankSoalUsecase usecase.BankSoalUsecase) *BankSoalHandler {
	return &BankSoalHandler{bankSoalUsecase: bankSoalUsecase}
}

func (h *BankSoalHandler) Create(c *fiber.Ctx) error {
	userID, _ := c.Locals(middleware.LocalUserID).(string)

	var req usecase.CreateBankSoalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	bs, err := h.bankSoalUsecase.Create(c.Context(), userID, req)
	if err != nil {
		if errors.Is(err, usecase.ErrMapelNotFound) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat bank soal", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Bank soal berhasil dibuat", bs)
}

func (h *BankSoalHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	mapelID := c.Query("mapel_id", "")
	createdBy := c.Query("created_by", "")
	search := c.Query("search", "")

	filter := repo.BankSoalFilter{
		MapelID:   mapelID,
		CreatedBy: createdBy,
		Search:    search,
		Page:      page,
		Limit:     limit,
	}

	list, total, err := h.bankSoalUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar bank soal", err.Error())
	}

	return response.Paginated(c, "Daftar bank soal", list, page, limit, total)
}

func (h *BankSoalHandler) GetByID(c *fiber.Ctx) error {
	id := c.Params("id")
	bs, err := h.bankSoalUsecase.GetByID(c.Context(), id)
	if err != nil {
		if errors.Is(err, usecase.ErrBankSoalNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Bank soal tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail bank soal", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail bank soal", bs)
}

func (h *BankSoalHandler) Update(c *fiber.Ctx) error {
	id := c.Params("id")
	var req usecase.UpdateBankSoalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	bs, err := h.bankSoalUsecase.Update(c.Context(), id, req)
	if err != nil {
		if errors.Is(err, usecase.ErrBankSoalNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Bank soal tidak ditemukan", nil)
		}
		if errors.Is(err, usecase.ErrMapelNotFound) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui bank soal", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Bank soal berhasil diperbarui", bs)
}

func (h *BankSoalHandler) Delete(c *fiber.Ctx) error {
	id := c.Params("id")
	if err := h.bankSoalUsecase.Delete(c.Context(), id); err != nil {
		if errors.Is(err, usecase.ErrBankSoalNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Bank soal tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus bank soal", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Bank soal berhasil dihapus", nil)
}
