package handler

import (
	"errors"
	"strconv"
	"time"

	"tesonline/internal/delivery/http/middleware"
	"tesonline/internal/domain"
	"tesonline/internal/pkg/response"
	"tesonline/internal/pkg/validator"
	repo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
)

type ExamHandler struct {
	examUsecase usecase.ExamUsecase
}

func NewExamHandler(examUsecase usecase.ExamUsecase) *ExamHandler {
	return &ExamHandler{examUsecase: examUsecase}
}

func (h *ExamHandler) Create(c *fiber.Ctx) error {
	var req usecase.CreateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}
	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}
	event, err := h.examUsecase.Create(c.Context(), c.Locals(middleware.LocalUserID).(string), req)
	if err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Gagal membuat event ujian", err.Error())
	}
	return response.Success(c, fiber.StatusCreated, "Event ujian berhasil dibuat", event)
}

func (h *ExamHandler) GetAll(c *fiber.Ctx) error {
	page, _ := strconv.ParseInt(c.Query("page", "1"), 10, 64)
	limit, _ := strconv.ParseInt(c.Query("limit", "10"), 10, 64)
	filter := repo.EventFilter{
		Status: domain.StatusUjian(c.Query("status")), Page: page, Limit: limit,
	}
	events, total, err := h.examUsecase.GetAll(c.Context(), filter)
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar event ujian", err.Error())
	}
	return response.Paginated(c, "Daftar event ujian", events, page, limit, total)
}

func (h *ExamHandler) GetByID(c *fiber.Ctx) error {
	event, err := h.examUsecase.GetByID(c.Context(), c.Params("id"))
	if err != nil {
		return examError(c, err, "Gagal mengambil detail event ujian")
	}
	return response.Success(c, fiber.StatusOK, "Detail event ujian", event)
}

func (h *ExamHandler) Update(c *fiber.Ctx) error {
	var req usecase.UpdateEventRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}
	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}
	event, err := h.examUsecase.Update(c.Context(), c.Params("id"), req)
	if err != nil {
		return examError(c, err, "Gagal memperbarui event ujian")
	}
	return response.Success(c, fiber.StatusOK, "Event ujian berhasil diperbarui", event)
}

func (h *ExamHandler) Delete(c *fiber.Ctx) error {
	if err := h.examUsecase.Delete(c.Context(), c.Params("id")); err != nil {
		return examError(c, err, "Gagal menghapus event ujian")
	}
	return response.Success(c, fiber.StatusOK, "Event ujian berhasil dihapus", nil)
}

func (h *ExamHandler) Activate(c *fiber.Ctx) error {
	event, err := h.examUsecase.Activate(c.Context(), c.Params("id"), time.Now())
	if err != nil {
		return examError(c, err, "Gagal mengaktifkan event ujian")
	}
	return response.Success(c, fiber.StatusOK, "Event ujian berhasil diaktifkan", event)
}

func (h *ExamHandler) ListParticipants(c *fiber.Ctx) error {
	participants, err := h.examUsecase.ListParticipants(c.Context(), c.Params("id"))
	if err != nil {
		return examError(c, err, "Gagal mengambil daftar peserta ujian")
	}
	return response.Success(c, fiber.StatusOK, "Daftar peserta ujian", participants)
}

func (h *ExamHandler) Results(c *fiber.Ctx) error {
	participants, err := h.examUsecase.Results(c.Context(), c.Params("id"))
	if err != nil {
		return examError(c, err, "Gagal mengambil hasil ujian")
	}
	return response.Success(c, fiber.StatusOK, "Hasil ujian", participants)
}

func (h *ExamHandler) GradeEssay(c *fiber.Ctx) error {
	var req usecase.GradeEssayRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}
	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}
	if err := h.examUsecase.GradeEssay(c.Context(), c.Params("id"), c.Params("pid"), req); err != nil {
		return examError(c, err, "Gagal menilai jawaban essay")
	}
	return response.Success(c, fiber.StatusOK, "Jawaban essay berhasil dinilai", nil)
}

func (h *ExamHandler) StudentEvents(c *fiber.Ctx) error {
	events, err := h.examUsecase.StudentEvents(c.Context(), c.Locals(middleware.LocalUserID).(string))
	if err != nil {
		return response.Error(c, fiber.StatusInternalServerError, "Gagal mengambil daftar ujian siswa", err.Error())
	}
	return response.Success(c, fiber.StatusOK, "Daftar ujian siswa", events)
}

func (h *ExamHandler) Start(c *fiber.Ctx) error {
	attempt, err := h.examUsecase.Start(c.Context(), c.Params("id"), c.Locals(middleware.LocalUserID).(string), time.Now())
	if err != nil {
		return examError(c, err, "Gagal memulai ujian")
	}
	return response.Success(c, fiber.StatusOK, "Ujian dimulai", attempt)
}

func (h *ExamHandler) SaveAnswer(c *fiber.Ctx) error {
	var req usecase.AnswerRequest
	if err := c.BodyParser(&req); err != nil {
		return response.Error(c, fiber.StatusBadRequest, "Payload request tidak valid", err.Error())
	}
	if valErrors := validator.Validate(&req); valErrors != nil {
		return response.Error(c, fiber.StatusUnprocessableEntity, "Validasi gagal", valErrors)
	}
	if err := h.examUsecase.SaveAnswer(c.Context(), c.Params("id"), c.Locals(middleware.LocalUserID).(string), req, time.Now()); err != nil {
		return examError(c, err, "Gagal menyimpan jawaban")
	}
	return response.Success(c, fiber.StatusOK, "Jawaban berhasil disimpan", nil)
}

func (h *ExamHandler) Submit(c *fiber.Ctx) error {
	participant, err := h.examUsecase.Submit(c.Context(), c.Params("id"), c.Locals(middleware.LocalUserID).(string), time.Now())
	if err != nil {
		return examError(c, err, "Gagal submit ujian")
	}
	return response.Success(c, fiber.StatusOK, "Ujian berhasil disubmit", participant)
}

func (h *ExamHandler) StudentResult(c *fiber.Ctx) error {
	result, err := h.examUsecase.StudentResult(c.Context(), c.Params("id"), c.Locals(middleware.LocalUserID).(string))
	if err != nil {
		return examError(c, err, "Gagal mengambil hasil ujian")
	}
	return response.Success(c, fiber.StatusOK, "Hasil ujian", result)
}

func examError(c *fiber.Ctx, err error, message string) error {
	switch {
	case errors.Is(err, usecase.ErrEventNotFound), errors.Is(err, usecase.ErrParticipantNotFound):
		return response.Error(c, fiber.StatusNotFound, err.Error(), nil)
	case errors.Is(err, usecase.ErrAttemptFinished):
		return response.Error(c, fiber.StatusConflict, err.Error(), nil)
	case errors.Is(err, usecase.ErrAttemptNotStarted), errors.Is(err, usecase.ErrAttemptNotActive):
		return response.Error(c, fiber.StatusConflict, err.Error(), nil)
	case errors.Is(err, usecase.ErrExamWindowClosed):
		return response.Error(c, fiber.StatusForbidden, err.Error(), nil)
	case errors.Is(err, usecase.ErrNoQuestions):
		return response.Error(c, fiber.StatusUnprocessableEntity, err.Error(), nil)
	default:
		return response.Error(c, fiber.StatusBadRequest, message, err.Error())
	}
}
