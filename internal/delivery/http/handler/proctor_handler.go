package handler

import (
	"errors"
	"time"

	"tesonline/internal/delivery/http/middleware"
	"tesonline/internal/domain"
	"tesonline/internal/pkg/response"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type ProctorHandler struct {
	proctorUsecase usecase.ProctorUsecase
}

func NewProctorHandler(proctorUsecase usecase.ProctorUsecase) *ProctorHandler {
	return &ProctorHandler{proctorUsecase: proctorUsecase}
}

type proctorControlRequest struct {
	Reason  string `json:"reason" validate:"max=255"`
	Minutes int    `json:"minutes" validate:"min=1,max=180"`
}

type OnlineObserver interface {
	IsOnline(string, string) bool
}

func (h *ProctorHandler) Dashboard(observer OnlineObserver) fiber.Handler {
	return func(c *fiber.Ctx) error {
		dashboard, err := h.proctorUsecase.Dashboard(c.Context(), c.Params("id"),
			c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)),
			c.Query("room_id"))
		if err != nil {
			return respondProctorError(c, err)
		}
		for i := range dashboard.Participants {
			participant := &dashboard.Participants[i]
			if participant.Siswa != nil {
				participant.Online = observer.IsOnline(dashboard.EventID, participant.Siswa.UserID)
			}
		}
		return response.Success(c, fiber.StatusOK, "Dashboard pengawas berhasil dimuat", dashboard)
	}
}

func (h *ProctorHandler) Violations(c *fiber.Ctx) error {
	violations, err := h.proctorUsecase.Violations(c.Context(), c.Params("id"),
		c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)))
	if err != nil {
		return respondProctorError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Log pelanggaran berhasil dimuat", violations)
}

func (h *ProctorHandler) Rooms(c *fiber.Ctx) error {
	rooms, err := h.proctorUsecase.Rooms(c.Context(), c.Params("id"),
		c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)))
	if err != nil {
		return respondProctorError(c, err)
	}
	return response.Success(c, fiber.StatusOK, "Daftar ruang berhasil dimuat", rooms)
}

func (h *ProctorHandler) Block(hub Broadcaster) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := new(proctorControlRequest)
		if err := c.BodyParser(req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		}
		participant, err := h.proctorUsecase.Block(c.Context(), c.Params("id"),
			c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)),
			c.Params("pid"), req.Reason, time.Now())
		if err != nil {
			return respondProctorError(c, err)
		}
		hub.BroadcastToProctors(c.Params("id"), "PARTICIPANT_BLOCKED", participant)
		hub.SendToUser(c.Params("id"), participantSiswaUserID(participant), "EXAM_BLOCKED",
			fiber.Map{"message": "Akses ujian Anda diblokir oleh pengawas."})
		return response.Success(c, fiber.StatusOK, "Peserta berhasil diblokir", participant)
	}
}

func (h *ProctorHandler) Unblock(hub Broadcaster) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := new(proctorControlRequest)
		if err := c.BodyParser(req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		}
		participant, err := h.proctorUsecase.Unblock(c.Context(), c.Params("id"),
			c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)),
			c.Params("pid"), req.Reason, time.Now())
		if err != nil {
			return respondProctorError(c, err)
		}
		hub.BroadcastToProctors(c.Params("id"), "PARTICIPANT_UNBLOCKED", participant)
		hub.SendToUser(c.Params("id"), participantSiswaUserID(participant), "EXAM_UNBLOCKED",
			fiber.Map{"message": "Akses ujian Anda telah dibuka kembali."})
		return response.Success(c, fiber.StatusOK, "Blokir peserta berhasil dibuka", participant)
	}
}

func (h *ProctorHandler) ExtendTime(hub Broadcaster) fiber.Handler {
	return func(c *fiber.Ctx) error {
		req := new(proctorControlRequest)
		if err := c.BodyParser(req); err != nil {
			return response.Error(c, fiber.StatusBadRequest, "Format permintaan tidak valid", err.Error())
		}
		participants, err := h.proctorUsecase.ExtendTime(c.Context(), c.Params("id"),
			c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)),
			c.Params("pid"), c.Query("room_id"), req.Minutes)
		if err != nil {
			return respondProctorError(c, err)
		}
		hub.BroadcastToProctors(c.Params("id"), "TIME_EXTENDED", participants)
		return response.Success(c, fiber.StatusOK, "Waktu ujian berhasil diperpanjang", participants)
	}
}

func (h *ProctorHandler) ForceSubmit(hub Broadcaster) fiber.Handler {
	return func(c *fiber.Ctx) error {
		participants, err := h.proctorUsecase.ForceSubmit(c.Context(), c.Params("id"),
			c.Locals(middleware.LocalUserID).(string), domain.Role(c.Locals(middleware.LocalRole).(string)),
			c.Params("pid"), c.Query("room_id"))
		if err != nil {
			return respondProctorError(c, err)
		}
		hub.BroadcastToProctors(c.Params("id"), "PARTICIPANTS_SUBMITTED", participants)
		for _, participant := range participants {
			hub.SendToUser(c.Params("id"), participantSiswaUserID(&participant), "EXAM_SUBMITTED",
				fiber.Map{"message": "Ujian Anda telah dikumpulkan oleh pengawas."})
		}
		return response.Success(c, fiber.StatusOK, "Ujian peserta berhasil dikumpulkan", participants)
	}
}

type Broadcaster interface {
	BroadcastToProctors(string, string, interface{})
	SendToUser(string, string, string, interface{})
}

func participantSiswaUserID(participant *domain.EventPeserta) string {
	if participant == nil || participant.Siswa == nil {
		return ""
	}
	return participant.Siswa.UserID
}

func respondProctorError(c *fiber.Ctx, err error) error {
	switch {
	case errors.Is(err, usecase.ErrProctorAccessDenied):
		return response.Error(c, fiber.StatusForbidden, err.Error(), nil)
	case errors.Is(err, usecase.ErrProctorTargetInvalid):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), nil)
	case errors.Is(err, usecase.ErrParticipantNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
	default:
		return response.Error(c, fiber.StatusInternalServerError, "Gagal memproses permintaan pengawas", err.Error())
	}
}
