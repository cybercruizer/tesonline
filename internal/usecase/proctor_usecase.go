package usecase

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrProctorAccessDenied  = errors.New("akses proctoring ditolak")
	ErrProctorTargetInvalid = errors.New("peserta tidak ditemukan atau tidak dapat diubah")
)

type RoomSummary struct {
	RuangID        string `json:"ruang_id"`
	RuangNama      string `json:"ruang_nama"`
	Total          int    `json:"total"`
	Started        int    `json:"started"`
	Active         int    `json:"active"`
	Done           int    `json:"done"`
	Blocked        int    `json:"blocked"`
	Violations     int    `json:"violations"`
	AverageSeconds int    `json:"average_seconds"`
}

type ProctorSummary struct {
	Total          int           `json:"total"`
	Started        int           `json:"started"`
	Active         int           `json:"active"`
	Done           int           `json:"done"`
	Blocked        int           `json:"blocked"`
	Violations     int           `json:"violations"`
	AverageSeconds int           `json:"average_seconds"`
	Rooms          []RoomSummary `json:"rooms"`
}

type ProctorDashboard struct {
	EventID      string                `json:"event_id"`
	EventNama    string                `json:"event_nama"`
	Summary      ProctorSummary        `json:"summary"`
	Participants []domain.EventPeserta `json:"participants"`
	Violations   []domain.ViolationLog `json:"violations"`
}

type ProctorUsecase interface {
	Dashboard(context.Context, string, string, domain.Role, string) (*ProctorDashboard, error)
	Violations(context.Context, string, string, domain.Role) ([]domain.ViolationLog, error)
	Rooms(context.Context, string, string, domain.Role) ([]domain.RuangUjian, error)
	AuthorizeConnection(context.Context, string, string, domain.Role) (*domain.EventPeserta, error)
	RecordViolation(context.Context, string, string, domain.TipeViolation, time.Time, int) (*domain.EventPeserta, bool, error)
	Block(context.Context, string, string, domain.Role, string, string, time.Time) (*domain.EventPeserta, error)
	Unblock(context.Context, string, string, domain.Role, string, string, time.Time) (*domain.EventPeserta, error)
	ExtendTime(context.Context, string, string, domain.Role, string, string, int) ([]domain.EventPeserta, error)
	ForceSubmit(context.Context, string, string, domain.Role, string, string) ([]domain.EventPeserta, error)
}

type proctorUsecase struct {
	exams ExamUsecase
	repo  repo.ProctorRepository
}

func NewProctorUsecase(exams ExamUsecase, repository repo.ProctorRepository) ProctorUsecase {
	return &proctorUsecase{exams: exams, repo: repository}
}

func (u *proctorUsecase) authorize(ctx context.Context, eventID, userID string, role domain.Role) (*domain.EventUjian, error) {
	event, err := u.exams.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if role == domain.RoleAdmin {
		return event, nil
	}
	allowed, err := u.repo.CanProctor(ctx, eventID, userID)
	if err != nil {
		return nil, err
	}
	if !allowed {
		return nil, ErrProctorAccessDenied
	}
	return event, nil
}

func (u *proctorUsecase) Dashboard(ctx context.Context, eventID, userID string, role domain.Role, roomID string) (*ProctorDashboard, error) {
	event, err := u.authorize(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	roomScope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	participants = filterParticipantsByScope(participants, roomScope, allRooms)
	if roomID != "" && !roomAllowed(roomID, roomScope, allRooms) {
		return nil, ErrProctorAccessDenied
	}
	rooms, err := u.repo.ListRooms(ctx, eventID)
	if err != nil {
		return nil, err
	}
	rooms = filterRoomsByScope(rooms, roomScope, allRooms)
	violations, err := u.repo.ListViolations(ctx, eventID)
	if err != nil {
		return nil, err
	}
	violations = filterViolationsByScope(violations, roomScope, allRooms)

	summary := summarizeParticipants(participants)
	roomSummaries := make([]RoomSummary, 0, len(rooms)+1)
	for _, room := range rooms {
		roomParticipants := make([]domain.EventPeserta, 0)
		for _, participant := range participants {
			if participant.RuangID != nil && *participant.RuangID == room.ID {
				roomParticipants = append(roomParticipants, participant)
			}
		}
		roomSummary := summarizeParticipants(roomParticipants)
		roomSummaries = append(roomSummaries, RoomSummary{
			RuangID: room.ID, RuangNama: room.Nama,
			Total: roomSummary.Total, Started: roomSummary.Started, Active: roomSummary.Active,
			Done: roomSummary.Done, Blocked: roomSummary.Blocked,
			Violations: roomSummary.Violations, AverageSeconds: roomSummary.AverageSeconds,
		})
	}
	summary.Rooms = roomSummaries

	filteredParticipants := make([]domain.EventPeserta, 0, len(participants))
	for _, participant := range participants {
		if roomID == "" || (participant.RuangID != nil && *participant.RuangID == roomID) {
			filteredParticipants = append(filteredParticipants, participant)
		}
	}
	filteredViolations := make([]domain.ViolationLog, 0, len(violations))
	for _, violation := range violations {
		if roomID == "" || (violation.EventPeserta != nil && violation.EventPeserta.RuangID != nil &&
			*violation.EventPeserta.RuangID == roomID) {
			filteredViolations = append(filteredViolations, violation)
		}
	}
	return &ProctorDashboard{
		EventID: event.ID, EventNama: event.Nama, Summary: summary,
		Participants: filteredParticipants, Violations: filteredViolations,
	}, nil
}

func summarizeParticipants(participants []domain.EventPeserta) ProctorSummary {
	summary := ProctorSummary{Total: len(participants)}
	var elapsed time.Duration
	var completed int
	for _, participant := range participants {
		summary.Violations += participant.TotalViolations
		if participant.WaktuMulai != nil {
			summary.Started++
		}
		switch participant.Status {
		case domain.StatusPesertaMengerjakan:
			summary.Active++
		case domain.StatusPesertaSelesai:
			summary.Done++
		case domain.StatusPesertaDiblokir:
			summary.Blocked++
		}
		if participant.WaktuMulai != nil && participant.WaktuSelesai != nil {
			elapsed += participant.WaktuSelesai.Sub(*participant.WaktuMulai)
			completed++
		}
	}
	if completed > 0 {
		summary.AverageSeconds = int(elapsed.Seconds()) / completed
	}
	return summary
}

func (u *proctorUsecase) Violations(ctx context.Context, eventID, userID string, role domain.Role) ([]domain.ViolationLog, error) {
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	roomScope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	violations, err := u.repo.ListViolations(ctx, eventID)
	if err != nil {
		return nil, err
	}
	return filterViolationsByScope(violations, roomScope, allRooms), nil
}

func (u *proctorUsecase) Rooms(ctx context.Context, eventID, userID string, role domain.Role) ([]domain.RuangUjian, error) {
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	roomScope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	rooms, err := u.repo.ListRooms(ctx, eventID)
	if err != nil {
		return nil, err
	}
	return filterRoomsByScope(rooms, roomScope, allRooms), nil
}

func (u *proctorUsecase) roomScope(ctx context.Context, eventID, userID string, role domain.Role) (map[string]struct{}, bool, error) {
	if role == domain.RoleAdmin {
		return nil, true, nil
	}
	rooms, allRooms, err := u.repo.ProctorRoomScope(ctx, eventID, userID)
	if err != nil {
		return nil, false, err
	}
	if len(rooms) == 0 && !allRooms {
		return nil, false, ErrProctorAccessDenied
	}
	scope := make(map[string]struct{}, len(rooms))
	for _, roomID := range rooms {
		scope[roomID] = struct{}{}
	}
	return scope, allRooms, nil
}

func roomAllowed(roomID string, scope map[string]struct{}, allRooms bool) bool {
	if allRooms {
		return true
	}
	_, allowed := scope[roomID]
	return allowed
}

func filterParticipantsByScope(participants []domain.EventPeserta, scope map[string]struct{}, allRooms bool) []domain.EventPeserta {
	if allRooms {
		return participants
	}
	filtered := make([]domain.EventPeserta, 0, len(participants))
	for _, participant := range participants {
		if participant.RuangID != nil && roomAllowed(*participant.RuangID, scope, false) {
			filtered = append(filtered, participant)
		}
	}
	return filtered
}

func filterRoomsByScope(rooms []domain.RuangUjian, scope map[string]struct{}, allRooms bool) []domain.RuangUjian {
	if allRooms {
		return rooms
	}
	filtered := make([]domain.RuangUjian, 0, len(rooms))
	for _, room := range rooms {
		if roomAllowed(room.ID, scope, false) {
			filtered = append(filtered, room)
		}
	}
	return filtered
}

func filterViolationsByScope(violations []domain.ViolationLog, scope map[string]struct{}, allRooms bool) []domain.ViolationLog {
	if allRooms {
		return violations
	}
	filtered := make([]domain.ViolationLog, 0, len(violations))
	for _, violation := range violations {
		if violation.EventPeserta != nil && violation.EventPeserta.RuangID != nil &&
			roomAllowed(*violation.EventPeserta.RuangID, scope, false) {
			filtered = append(filtered, violation)
		}
	}
	return filtered
}

func (u *proctorUsecase) AuthorizeConnection(ctx context.Context, eventID, userID string, role domain.Role) (*domain.EventPeserta, error) {
	if role == domain.RoleSiswa {
		participant, err := u.repo.ParticipantForUser(ctx, eventID, userID)
		if err != nil {
			return nil, err
		}
		if participant == nil || participant.Event == nil ||
			participant.Event.Status != domain.StatusUjianActive ||
			(participant.Status != domain.StatusPesertaMengerjakan && participant.Status != domain.StatusPesertaDiblokir) {
			return nil, ErrProctorAccessDenied
		}
		return participant, nil
	}
	if role != domain.RoleAdmin && role != domain.RoleGuru {
		return nil, ErrProctorAccessDenied
	}
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	_, _, err := u.roomScope(ctx, eventID, userID, role)
	return nil, err
}

func (u *proctorUsecase) RecordViolation(ctx context.Context, eventID, userID string, violationType domain.TipeViolation, now time.Time, duration int) (*domain.EventPeserta, bool, error) {
	participant, err := u.repo.ParticipantForUser(ctx, eventID, userID)
	if err != nil {
		return nil, false, err
	}
	if participant == nil || participant.Event == nil {
		return nil, false, ErrParticipantNotFound
	}
	if participant.Status != domain.StatusPesertaMengerjakan {
		return nil, false, errors.New("pelanggaran hanya dapat dicatat saat ujian berlangsung")
	}
	if violationType != domain.ViolationTabLeave && violationType != domain.ViolationTabReturn &&
		violationType != domain.ViolationBlur && violationType != domain.ViolationFocus {
		return nil, false, errors.New("tipe pelanggaran tidak valid")
	}
	participant, err = u.repo.RecordViolation(ctx, participant.ID, violationType, now, duration)
	if err != nil {
		return nil, false, err
	}
	maxViolations := participant.Event.ToleransiTabSwitch
	if (violationType == domain.ViolationTabLeave || violationType == domain.ViolationBlur) &&
		maxViolations > 0 && participant.TotalViolations >= maxViolations {
		if _, err := u.repo.RecordViolation(ctx, participant.ID, domain.ViolationBlocked, now, 0); err != nil {
			return nil, false, err
		}
		previous := participant
		participant, err = u.exams.ForceSubmit(ctx, eventID, participant.ID, now, true)
		if err != nil {
			return nil, false, err
		}
		participant.Siswa = previous.Siswa
		participant.Ruang = previous.Ruang
		participant.RuangID = previous.RuangID
		return participant, true, nil
	}
	return participant, false, nil
}

func (u *proctorUsecase) Block(ctx context.Context, eventID, userID string, role domain.Role, participantID, reason string, now time.Time) (*domain.EventPeserta, error) {
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	scope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if !participantInScope(participants, participantID, scope, allRooms) {
		return nil, ErrProctorTargetInvalid
	}
	if reason == "" {
		reason = "Diblokir oleh pengawas"
	}
	participant, err := u.repo.BlockParticipant(ctx, participantID, eventID, now, reason)
	if errors.Is(err, repo.ErrInvalidProctorState) {
		return nil, ErrProctorTargetInvalid
	}
	return participant, err
}

func (u *proctorUsecase) Unblock(ctx context.Context, eventID, userID string, role domain.Role, participantID, reason string, now time.Time) (*domain.EventPeserta, error) {
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	scope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	if !participantInScope(participants, participantID, scope, allRooms) {
		return nil, ErrProctorTargetInvalid
	}
	if reason == "" {
		reason = "Dibuka blokirnya oleh pengawas"
	}
	participant, err := u.repo.UnblockParticipant(ctx, participantID, eventID, now, reason)
	if errors.Is(err, repo.ErrInvalidProctorState) {
		return nil, ErrProctorTargetInvalid
	}
	return participant, err
}

func (u *proctorUsecase) ExtendTime(ctx context.Context, eventID, userID string, role domain.Role, participantID, roomID string, minutes int) ([]domain.EventPeserta, error) {
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	if minutes < 1 || minutes > 180 {
		return nil, errors.New("perpanjangan waktu harus antara 1 dan 180 menit")
	}
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	scope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	participants = filterParticipantsByScope(participants, scope, allRooms)
	if roomID != "" && !roomAllowed(roomID, scope, allRooms) {
		return nil, ErrProctorAccessDenied
	}
	targets := selectParticipants(participants, participantID, roomID)
	if len(targets) == 0 {
		return nil, ErrProctorTargetInvalid
	}
	updated := make([]domain.EventPeserta, 0, len(targets))
	for _, target := range targets {
		item, updateErr := u.repo.ExtendParticipantTime(ctx, target.ID, minutes*60)
		if updateErr != nil {
			if errors.Is(updateErr, repo.ErrInvalidProctorState) {
				continue
			}
			return nil, updateErr
		}
		updated = append(updated, *item)
	}
	if len(updated) == 0 {
		return nil, ErrProctorTargetInvalid
	}
	return updated, nil
}

func (u *proctorUsecase) ForceSubmit(ctx context.Context, eventID, userID string, role domain.Role, participantID, roomID string) ([]domain.EventPeserta, error) {
	if _, err := u.authorize(ctx, eventID, userID, role); err != nil {
		return nil, err
	}
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	scope, allRooms, err := u.roomScope(ctx, eventID, userID, role)
	if err != nil {
		return nil, err
	}
	participants = filterParticipantsByScope(participants, scope, allRooms)
	if roomID != "" && !roomAllowed(roomID, scope, allRooms) {
		return nil, ErrProctorAccessDenied
	}
	targets := selectParticipants(participants, participantID, roomID)
	if len(targets) == 0 {
		return nil, ErrProctorTargetInvalid
	}
	submitted := make([]domain.EventPeserta, 0, len(targets))
	for _, target := range targets {
		if target.Status != domain.StatusPesertaMengerjakan {
			continue
		}
		item, submitErr := u.exams.ForceSubmit(ctx, eventID, target.ID, time.Now(), false)
		if submitErr != nil {
			return nil, fmt.Errorf("gagal submit peserta %s: %w", target.ID, submitErr)
		}
		if item != nil {
			item.Siswa = target.Siswa
			item.Ruang = target.Ruang
			item.RuangID = target.RuangID
			submitted = append(submitted, *item)
		}
	}
	if len(submitted) == 0 {
		return nil, ErrProctorTargetInvalid
	}
	return submitted, nil
}

func participantInScope(participants []domain.EventPeserta, participantID string, scope map[string]struct{}, allRooms bool) bool {
	for _, participant := range participants {
		if participant.ID == participantID {
			return allRooms || participant.RuangID != nil && roomAllowed(*participant.RuangID, scope, false)
		}
	}
	return false
}

func selectParticipants(participants []domain.EventPeserta, participantID, roomID string) []domain.EventPeserta {
	selected := make([]domain.EventPeserta, 0, len(participants))
	for _, participant := range participants {
		if participantID != "" && participant.ID != participantID {
			continue
		}
		if roomID != "" && (participant.RuangID == nil || *participant.RuangID != roomID) {
			continue
		}
		selected = append(selected, participant)
	}
	return selected
}
