package handler

import (
	"errors"

	"tesonline/internal/delivery/http/middleware"
	"tesonline/internal/pkg/response"
	"tesonline/internal/pkg/validator"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type AuthHandler struct {
	authUsecase usecase.AuthUsecase
}

func NewAuthHandler(authUsecase usecase.AuthUsecase) *AuthHandler {
	return &AuthHandler{authUsecase: authUsecase}
}

func (h *AuthHandler) Login(c *fiber.Ctx) error {
	var req usecase.LoginRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	loginResp, err := h.authUsecase.Login(c.Context(), req)
	if err != nil {
		if errors.Is(err, usecase.ErrInvalidCredentials) {
			return response.Error(c, fiber.StatusUnauthorized, err.Error(), nil)
		}
		if errors.Is(err, usecase.ErrUserInactive) {
			return response.Error(c, fiber.StatusForbidden, err.Error(), nil)
		}
		return response.Error(c, fiber.StatusInternalServerError, "Gagal melakukan login", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Login berhasil", loginResp)
}

func (h *AuthHandler) Refresh(c *fiber.Ctx) error {
	var req usecase.RefreshTokenRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}

	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}

	tokenPair, err := h.authUsecase.RefreshToken(c.Context(), req.RefreshToken)
	if err != nil {
		return response.Error(c, fiber.StatusUnauthorized, "Token refresh tidak valid atau kedaluwarsa", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Token berhasil diperbarui", tokenPair)
}

func (h *AuthHandler) Me(c *fiber.Ctx) error {
	userID, ok := c.Locals(middleware.LocalUserID).(string)
	if !ok || userID == "" {
		return response.Error(c, fiber.StatusUnauthorized, "Sesi tidak valid", nil)
	}

	user, err := h.authUsecase.GetMe(c.Context(), userID)
	if err != nil {
		return response.Error(c, fiber.StatusNotFound, "Pengguna tidak ditemukan", err.Error())
	}

	return response.Success(c, fiber.StatusOK, "Data profil pengguna", user)
}
