package handler

import (
	"bytes"
	"errors"
	"strconv"
	"strings"

	"tesonline/internal/domain"
	"tesonline/internal/pkg/response"
	"tesonline/internal/pkg/validator"
	repo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type SoalHandler struct {
	soalUsecase       usecase.SoalUsecase
	soalImportUsecase usecase.SoalImportUsecase
}

func NewSoalHandler(
	soalUsecase usecase.SoalUsecase,
	soalImportUsecase usecase.SoalImportUsecase,
) *SoalHandler {
	return &SoalHandler{
		soalUsecase:       soalUsecase,
		soalImportUsecase: soalImportUsecase,
	}
}

func (h *SoalHandler) Create(c *fiber.Ctx) error {
	bankSoalID := c.Params("id")

	var req usecase.CreateSoalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if req.BankSoalID == "" {
		req.BankSoalID = bankSoalID
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	s, err := h.soalUsecase.Create(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrBankSoalNotFound) ||
			errors.Is(err, usecase.ErrInvalidTipeSoal) ||
			errors.Is(err, usecase.ErrInvalidKesulitan) ||
			errors.Is(err, usecase.ErrOpsiPGHarusSatu) ||
			errors.Is(err, usecase.ErrOpsiPGKompleksMin1) ||
			errors.Is(err, usecase.ErrOpsiBenarSalah) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat soal", err.Error())
	}

	return response.Success(c, fiber.StatusCreated, "Soal berhasil dibuat", s)
}

func (h *SoalHandler) GetAll(c *fiber.Ctx) error {
	bankSoalID := c.Params("id")
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	tipe := domain.TipeSoal(c.Query("tipe", ""))
	tingkatKesulitan := domain.TingkatKesulitan(c.Query("tingkat_kesulitan", ""))
	tags := c.Query("tags", "")
	search := c.Query("search", "")

	filter := repo.SoalFilter{
		BankSoalID:       bankSoalID,
		Tipe:             tipe,
		TingkatKesulitan: tingkatKesulitan,
		Tags:             tags,
		Search:           search,
		Page:             page,
		Limit:            limit,
	}

	list, total, err := h.soalUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar soal", err.Error())
	}

	return response.Paginated(c, "Daftar soal", list, page, limit, total)
}

func (h *SoalHandler) GetByID(c *fiber.Ctx) error {
	soalID := c.Params("soalId")
	if soalID == "" {
		soalID = c.Params("id")
	}

	s, err := h.soalUsecase.GetByID(c.Context(), soalID)
	if err != nil {
		if errors.Is(err, usecase.ErrSoalNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Soal tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil detail soal", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Detail soal", s)
}

func (h *SoalHandler) Update(c *fiber.Ctx) error {
	soalID := c.Params("soalId")
	if soalID == "" {
		soalID = c.Params("id")
	}

	var req usecase.UpdateSoalRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	s, err := h.soalUsecase.Update(c.Context(), soalID, req)
	if err != nil {
		if errors.Is(err, usecase.ErrSoalNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Soal tidak ditemukan", nil)
		}
		if errors.Is(err, usecase.ErrInvalidTipeSoal) ||
			errors.Is(err, usecase.ErrInvalidKesulitan) ||
			errors.Is(err, usecase.ErrOpsiPGHarusSatu) ||
			errors.Is(err, usecase.ErrOpsiPGKompleksMin1) ||
			errors.Is(err, usecase.ErrOpsiBenarSalah) {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memperbarui soal", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Soal berhasil diperbarui", s)
}

func (h *SoalHandler) Delete(c *fiber.Ctx) error {
	soalID := c.Params("soalId")
	if soalID == "" {
		soalID = c.Params("id")
	}

	if err := h.soalUsecase.Delete(c.Context(), soalID); err != nil {
		if errors.Is(err, usecase.ErrSoalNotFound) {
			return response.Error(c, fiber.StatusNotFound, "Soal tidak ditemukan", nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menghapus soal", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Soal berhasil dihapus", nil)
}

func (h *SoalHandler) Import(c *fiber.Ctx) error {
	bankSoalID := c.Params("id")
	contentType := c.Get("Content-Type")

	// 1. Multipart Form File (CSV or JSON)
	if strings.Contains(contentType, "multipart/form-data") {
		fileHeader, err := c.FormFile("file")
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, "File 'file' tidak ditemukan dalam form-data", err.Error())
		}

		file, err := fileHeader.Open()
		if err != nil {
			return response.Error(c, fiber.StatusInternalServerError, "Gagal membuka file", err.Error())
		}
		defer file.Close()

		filename := strings.ToLower(fileHeader.Filename)
		if strings.HasSuffix(filename, ".json") {
			res, err := h.soalImportUsecase.ImportJSON(c.Context(), bankSoalID, file)
			if err != nil {
				return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
			}
			return response.Success(c, fiber.StatusOK, "Import soal JSON selesai", res)
		}

		res, err := h.soalImportUsecase.ImportCSV(c.Context(), bankSoalID, file)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Success(c, fiber.StatusOK, "Import soal CSV selesai", res)
	}

	// 2. Direct JSON body
	if strings.Contains(contentType, "application/json") {
		reader := bytes.NewReader(c.Body())
		res, err := h.soalImportUsecase.ImportJSON(c.Context(), bankSoalID, reader)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}
		return response.Success(c, fiber.StatusOK, "Import soal JSON selesai", res)
	}

	// 3. Direct CSV text body
	reader := bytes.NewReader(c.Body())
	res, err := h.soalImportUsecase.ImportCSV(c.Context(), bankSoalID, reader)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
	}
	return response.Success(c, fiber.StatusOK, "Import soal CSV selesai", res)
}
