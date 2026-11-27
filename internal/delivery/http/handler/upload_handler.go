package handler

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"tesonline/internal/config"
	"tesonline/internal/pkg/response"

	"github.com/gofiber/fiber/v2"
	"github.com/google/uuid"
)

type UploadHandler struct {
	cfg *config.Config
}

func NewUploadHandler(cfg *config.Config) *UploadHandler {
	return &UploadHandler{cfg: cfg}
}

func (h *UploadHandler) UploadMedia(c *fiber.Ctx) error {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "File 'file' tidak ditemukan dalam form-data", err.Error())
	}

	maxSize := h.cfg.MaxUploadSize
	if maxSize <= 0 {
		maxSize = 10 * 1024 * 1024 // 10MB default
	}

	if fileHeader.Size > maxSize {
		return response.Error(c, fiber.StatusBadRequest, fmt.Sprintf("Ukuran file melebihi batas maksimal (%d bytes)", maxSize), nil)
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	allowed := map[string]bool{
		".jpg":  true,
		".jpeg": true,
		".png":  true,
		".gif":  true,
		".webp": true,
		".svg":  true,
	}

	if !allowed[ext] {
		return response.Error(c, fiber.StatusBadRequest, "Tipe file tidak didukung (hanya gambar: jpg, jpeg, png, gif, webp, svg)", nil)
	}

	// Ensure upload directory exists
	uploadDir := h.cfg.UploadDir
	if uploadDir == "" {
		uploadDir = "./uploads"
	}
	if err := os.MkdirAll(uploadDir, 0755); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal membuat direktori upload", err.Error())
	}

	newFilename := fmt.Sprintf("%s%s", uuid.NewString(), ext)
	dst := filepath.Join(uploadDir, newFilename)

	if err := c.SaveFile(fileHeader, dst); err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal menyimpan file", err.Error())
	}

	fileURL := fmt.Sprintf("/uploads/%s", newFilename)

	return response.Success(c, fiber.StatusCreated, "File berhasil diunggah", fiber.Map{
		"url":       fileURL,
		"filename":  newFilename,
		"size":      fileHeader.Size,
		"mime_type": fileHeader.Header.Get("Content-Type"),
	})
}
