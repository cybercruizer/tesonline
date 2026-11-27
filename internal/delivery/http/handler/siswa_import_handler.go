package handler

import (
	"bytes"
	"strings"

	"tesonline/internal/pkg/response"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type SiswaImportHandler struct {
	importUsecase usecase.SiswaImportUsecase
}

func NewSiswaImportHandler(importUsecase usecase.SiswaImportUsecase) *SiswaImportHandler {
	return &SiswaImportHandler{importUsecase: importUsecase}
}

func (h *SiswaImportHandler) ImportCSV(c *fiber.Ctx) error {
	contentType := c.Get("Content-Type")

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

		res, err := h.importUsecase.ImportCSV(c.Context(), file)
		if err != nil {
			return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
		}

		return response.Success(c, fiber.StatusOK, "Proses import siswa selesai", res)
	}

	// Support raw CSV text in body
	body := c.Body()
	if len(body) == 0 {
		return response.Error(c, fiber.StatusBadRequest, "Body request atau file CSV kosong", nil)
	}

	reader := bytes.NewReader(body)
	res, err := h.importUsecase.ImportCSV(c.Context(), reader)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, err.Error(), nil)
	}

	return response.Success(c, fiber.StatusOK, "Proses import siswa selesai", res)
}
