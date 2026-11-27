package usecase

import (
	"context"
	"crypto/rand"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	mathrand "math/rand"
	"sort"
	"strings"
	"time"
	"unicode"

	"gorm.io/gorm"
	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrEventNotFound       = errors.New("event ujian tidak ditemukan")
	ErrParticipantNotFound = errors.New("peserta ujian tidak ditemukan")
	ErrAttemptNotStarted   = errors.New("ujian belum dimulai")
	ErrAttemptNotActive    = errors.New("ujian tidak sedang berlangsung")
	ErrAttemptFinished     = errors.New("ujian sudah selesai")
	ErrExamWindowClosed    = errors.New("ujian berada di luar jadwal")
	ErrNoQuestions         = errors.New("jumlah soal tidak mencukupi")
)

type CreateEventRequest struct {
	Nama               string                    `json:"nama" validate:"required,max=150"`
	MapelID            string                    `json:"mapel_id" validate:"required"`
	BankSoalID         string                    `json:"bank_soal_id" validate:"required"`
	JumlahSoal         int                       `json:"jumlah_soal" validate:"required,min=1"`
	DurasiMenit        int                       `json:"durasi_menit" validate:"required,min=1"`
	JadwalMulai        time.Time                 `json:"jadwal_mulai" validate:"required"`
	JadwalSelesai      time.Time                 `json:"jadwal_selesai" validate:"required"`
	AcakSoal           *bool                     `json:"acak_soal"`
	AcakOpsi           *bool                     `json:"acak_opsi"`
	TampilkanHasil     bool                      `json:"tampilkan_hasil"`
	NavigasiSoal       *bool                     `json:"navigasi_soal"`
	ToleransiTabSwitch *int                      `json:"toleransi_tab_switch"`
	Kelas              []repo.KelasAssignment    `json:"kelas"`
	Pengawas           []repo.PengawasAssignment `json:"pengawas"`
}

type UpdateEventRequest struct {
	Nama               string                    `json:"nama" validate:"omitempty,max=150"`
	MapelID            string                    `json:"mapel_id,omitempty"`
	BankSoalID         string                    `json:"bank_soal_id,omitempty"`
	JumlahSoal         int                       `json:"jumlah_soal,omitempty" validate:"omitempty,min=1"`
	DurasiMenit        int                       `json:"durasi_menit,omitempty" validate:"omitempty,min=1"`
	JadwalMulai        *time.Time                `json:"jadwal_mulai,omitempty"`
	JadwalSelesai      *time.Time                `json:"jadwal_selesai,omitempty"`
	AcakSoal           *bool                     `json:"acak_soal,omitempty"`
	AcakOpsi           *bool                     `json:"acak_opsi,omitempty"`
	TampilkanHasil     *bool                     `json:"tampilkan_hasil,omitempty"`
	NavigasiSoal       *bool                     `json:"navigasi_soal,omitempty"`
	ToleransiTabSwitch *int                      `json:"toleransi_tab_switch,omitempty"`
	Kelas              []repo.KelasAssignment    `json:"kelas"`
	Pengawas           []repo.PengawasAssignment `json:"pengawas"`
}

type AnswerRequest struct {
	SoalID  string `json:"soal_id" validate:"required"`
	Jawaban string `json:"jawaban"`
}

type GradeEssayRequest struct {
	SoalID string  `json:"soal_id" validate:"required"`
	Poin   float64 `json:"poin" validate:"gte=0"`
}

type QuestionOptionResponse struct {
	ID     string `json:"id"`
	Konten string `json:"konten"`
	Urutan int    `json:"urutan"`
}

type ExamQuestionResponse struct {
	ID               string                   `json:"id"`
	Tipe             domain.TipeSoal          `json:"tipe"`
	Konten           string                   `json:"konten"`
	TingkatKesulitan domain.TingkatKesulitan  `json:"tingkat_kesulitan"`
	BobotPoin        int                      `json:"bobot_poin"`
	MediaURL         string                   `json:"media_url,omitempty"`
	Opsi             []QuestionOptionResponse `json:"opsi,omitempty"`
	Jawaban          string                   `json:"jawaban,omitempty"`
}

type ExamAttemptResponse struct {
	EventID      string                 `json:"event_id"`
	Status       domain.StatusPeserta   `json:"status"`
	WaktuMulai   *time.Time             `json:"waktu_mulai,omitempty"`
	BatasWaktu   time.Time              `json:"batas_waktu"`
	NavigasiSoal bool                   `json:"navigasi_soal"`
	Soal         []ExamQuestionResponse `json:"soal"`
}

type ExamResultQuestion struct {
	ID        string          `json:"id"`
	Tipe      domain.TipeSoal `json:"tipe"`
	Konten    string          `json:"konten"`
	Jawaban   string          `json:"jawaban"`
	IsCorrect *bool           `json:"is_correct,omitempty"`
	Poin      float64         `json:"poin"`
	BobotPoin int             `json:"bobot_poin"`
}

type StudentResultResponse struct {
	EventID      string               `json:"event_id"`
	EventNama    string               `json:"event_nama"`
	Status       domain.StatusPeserta `json:"status"`
	Skor         float64              `json:"skor"`
	WaktuMulai   *time.Time           `json:"waktu_mulai,omitempty"`
	WaktuSelesai *time.Time           `json:"waktu_selesai,omitempty"`
	Soal         []ExamResultQuestion `json:"soal"`
}

type ExamUsecase interface {
	Create(context.Context, string, CreateEventRequest) (*domain.EventUjian, error)
	GetByID(context.Context, string) (*domain.EventUjian, error)
	GetAll(context.Context, repo.EventFilter) ([]domain.EventUjian, int64, error)
	Update(context.Context, string, UpdateEventRequest) (*domain.EventUjian, error)
	Delete(context.Context, string) error
	Activate(context.Context, string, time.Time) (*domain.EventUjian, error)
	ListParticipants(context.Context, string) ([]domain.EventPeserta, error)
	StudentEvents(context.Context, string) ([]domain.EventUjian, error)
	Start(context.Context, string, string, time.Time) (*ExamAttemptResponse, error)
	SaveAnswer(context.Context, string, string, AnswerRequest, time.Time) error
	Submit(context.Context, string, string, time.Time) (*domain.EventPeserta, error)
	ForceSubmit(context.Context, string, string, time.Time, bool) (*domain.EventPeserta, error)
	StudentResult(context.Context, string, string) (*StudentResultResponse, error)
	GradeEssay(context.Context, string, string, GradeEssayRequest) error
	Results(context.Context, string) ([]domain.EventPeserta, error)
}

type examUsecase struct {
	repo repo.ExamRepository
}

func NewExamUsecase(repository repo.ExamRepository) ExamUsecase {
	return &examUsecase{repo: repository}
}

func (u *examUsecase) Create(ctx context.Context, creatorID string, req CreateEventRequest) (*domain.EventUjian, error) {
	if !req.JadwalMulai.Before(req.JadwalSelesai) {
		return nil, errors.New("jadwal selesai harus setelah jadwal mulai")
	}
	tolerance := 3
	if req.ToleransiTabSwitch != nil {
		tolerance = *req.ToleransiTabSwitch
	}
	if tolerance < 0 {
		return nil, errors.New("toleransi tab switch tidak boleh negatif")
	}
	event := &domain.EventUjian{
		Nama: req.Nama, MapelID: req.MapelID, BankSoalID: req.BankSoalID,
		JumlahSoal: req.JumlahSoal, DurasiMenit: req.DurasiMenit,
		JadwalMulai: req.JadwalMulai, JadwalSelesai: req.JadwalSelesai,
		AcakSoal: boolValue(req.AcakSoal, true), AcakOpsi: boolValue(req.AcakOpsi, true),
		TampilkanHasil: req.TampilkanHasil, NavigasiSoal: boolValue(req.NavigasiSoal, true),
		ToleransiTabSwitch: tolerance, Status: domain.StatusUjianDraft, CreatedBy: creatorID,
	}
	if err := u.repo.CreateEvent(ctx, event, req.Kelas, req.Pengawas); err != nil {
		return nil, err
	}
	return u.repo.FindEvent(ctx, event.ID)
}

func boolValue(value *bool, fallback bool) bool {
	if value == nil {
		return fallback
	}
	return *value
}

func (u *examUsecase) GetByID(ctx context.Context, id string) (*domain.EventUjian, error) {
	event, err := u.repo.FindEvent(ctx, id)
	if err != nil {
		return nil, err
	}
	if event == nil {
		return nil, ErrEventNotFound
	}
	return event, nil
}

func (u *examUsecase) GetAll(ctx context.Context, filter repo.EventFilter) ([]domain.EventUjian, int64, error) {
	return u.repo.FindEvents(ctx, filter)
}

func (u *examUsecase) Update(ctx context.Context, id string, req UpdateEventRequest) (*domain.EventUjian, error) {
	event, err := u.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if event.Status != domain.StatusUjianDraft && event.Status != domain.StatusUjianScheduled {
		return nil, errors.New("event tidak dapat diubah setelah ujian dimulai")
	}
	if event.Status == domain.StatusUjianScheduled && !time.Now().Before(event.JadwalMulai) {
		return nil, errors.New("event terjadwal tidak dapat diubah setelah jadwal mulai")
	}
	if req.Nama != "" {
		event.Nama = req.Nama
	}
	if req.MapelID != "" {
		event.MapelID = req.MapelID
	}
	if req.BankSoalID != "" {
		event.BankSoalID = req.BankSoalID
	}
	if req.JumlahSoal > 0 {
		event.JumlahSoal = req.JumlahSoal
	}
	if req.DurasiMenit > 0 {
		event.DurasiMenit = req.DurasiMenit
	}
	if req.JadwalMulai != nil {
		event.JadwalMulai = *req.JadwalMulai
	}
	if req.JadwalSelesai != nil {
		event.JadwalSelesai = *req.JadwalSelesai
	}
	if req.AcakSoal != nil {
		event.AcakSoal = *req.AcakSoal
	}
	if req.AcakOpsi != nil {
		event.AcakOpsi = *req.AcakOpsi
	}
	if req.TampilkanHasil != nil {
		event.TampilkanHasil = *req.TampilkanHasil
	}
	if req.NavigasiSoal != nil {
		event.NavigasiSoal = *req.NavigasiSoal
	}
	if req.ToleransiTabSwitch != nil {
		if *req.ToleransiTabSwitch < 0 {
			return nil, errors.New("toleransi tab switch tidak boleh negatif")
		}
		event.ToleransiTabSwitch = *req.ToleransiTabSwitch
	}
	if !event.JadwalMulai.Before(event.JadwalSelesai) {
		return nil, errors.New("jadwal selesai harus setelah jadwal mulai")
	}
	kelas, pengawas := req.Kelas, req.Pengawas
	if kelas == nil {
		kelas = make([]repo.KelasAssignment, 0, len(event.Kelas))
		for _, assignment := range event.Kelas {
			kelas = append(kelas, repo.KelasAssignment{KelasID: assignment.KelasID, RuangID: assignment.RuangID})
		}
	}
	if pengawas == nil {
		pengawas = make([]repo.PengawasAssignment, 0, len(event.Pengawas))
		for _, assignment := range event.Pengawas {
			pengawas = append(pengawas, repo.PengawasAssignment{GuruID: assignment.GuruID, RuangID: assignment.RuangID})
		}
	}
	if err := u.repo.UpdateEvent(ctx, event, kelas, pengawas); err != nil {
		return nil, err
	}
	return u.repo.FindEvent(ctx, id)
}

func (u *examUsecase) Delete(ctx context.Context, id string) error {
	event, err := u.GetByID(ctx, id)
	if err != nil {
		return err
	}
	if event.Status != domain.StatusUjianDraft {
		return errors.New("hanya event draft yang dapat dihapus")
	}
	return u.repo.DeleteEvent(ctx, id)
}

func (u *examUsecase) Activate(ctx context.Context, id string, now time.Time) (*domain.EventUjian, error) {
	event, err := u.GetByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if event.Status != domain.StatusUjianDraft && event.Status != domain.StatusUjianScheduled {
		return nil, errors.New("hanya event draft atau terjadwal yang dapat diaktifkan")
	}
	if !now.Before(event.JadwalSelesai) {
		return nil, ErrExamWindowClosed
	}
	status := domain.StatusUjianScheduled
	if !now.Before(event.JadwalMulai) {
		status = domain.StatusUjianActive
	}
	if err := u.repo.SetEventStatus(ctx, id, status); err != nil {
		return nil, err
	}
	return u.GetByID(ctx, id)
}

func (u *examUsecase) ListParticipants(ctx context.Context, eventID string) ([]domain.EventPeserta, error) {
	if _, err := u.GetByID(ctx, eventID); err != nil {
		return nil, err
	}
	return u.repo.ListParticipants(ctx, eventID)
}

func (u *examUsecase) StudentEvents(ctx context.Context, userID string) ([]domain.EventUjian, error) {
	return u.repo.FindStudentEvents(ctx, userID)
}

func (u *examUsecase) Start(ctx context.Context, eventID, userID string, now time.Time) (*ExamAttemptResponse, error) {
	event, err := u.GetByID(ctx, eventID)
	if err != nil {
		return nil, err
	}
	participant, err := u.repo.FindParticipant(ctx, eventID, userID)
	if err != nil {
		return nil, err
	}
	if participant == nil {
		return nil, ErrParticipantNotFound
	}
	if now.Before(event.JadwalMulai) {
		return nil, ErrExamWindowClosed
	}
	if participant.Status == domain.StatusPesertaDiblokir {
		return nil, errors.New("peserta diblokir dari ujian")
	}
	if participant.Status == domain.StatusPesertaSelesai {
		return nil, ErrAttemptFinished
	}
	if participant.Status == domain.StatusPesertaBelumMulai && !now.Before(event.JadwalSelesai) {
		return nil, ErrExamWindowClosed
	}
	if participant.Status == domain.StatusPesertaBelumMulai &&
		event.Status != domain.StatusUjianActive && event.Status != domain.StatusUjianScheduled {
		return nil, ErrAttemptNotActive
	}
	if event.Status == domain.StatusUjianScheduled {
		if err := u.repo.SetEventStatus(ctx, event.ID, domain.StatusUjianActive); err != nil {
			return nil, err
		}
	}

	var questions []domain.Soal
	newAttempt := participant.WaktuMulai == nil
	if newAttempt {
		questions, err = u.repo.FindQuestions(ctx, event.BankSoalID)
		if err != nil {
			return nil, err
		}
		if len(questions) < event.JumlahSoal {
			return nil, ErrNoQuestions
		}
	}
	if participant.WaktuMulai == nil {
		started := now
		if err := u.repo.BeginParticipant(ctx, participant.ID, now); err != nil {
			return nil, err
		}
		participant.WaktuMulai = &started
		participant.Status = domain.StatusPesertaMengerjakan
	}
	deadline := attemptDeadline(event, participant.WaktuMulai, participant.TambahanWaktuDetik)
	if !now.Before(deadline) {
		_, err := u.submitParticipant(ctx, participant.ID, now, false)
		if err != nil {
			return nil, err
		}
		return nil, ErrAttemptFinished
	}

	if !newAttempt {
		_, existingQuestions, existingAnswers, loadErr := u.repo.LoadAttempt(ctx, participant.ID)
		if loadErr != nil {
			return nil, loadErr
		}
		if len(existingQuestions) > 0 {
			return u.buildAttempt(event, participant, &loadedAttempt{
				Questions: existingQuestions, Answers: existingAnswers,
			}, deadline)
		}
	}
	if questions == nil {
		questions, err = u.repo.FindQuestions(ctx, event.BankSoalID)
		if err != nil {
			return nil, err
		}
		if len(questions) < event.JumlahSoal {
			return nil, ErrNoQuestions
		}
	}
	if event.AcakSoal {
		seed, seedErr := randomSeed()
		if seedErr != nil {
			return nil, seedErr
		}
		mathrand.New(mathrand.NewSource(seed)).Shuffle(len(questions), func(i, j int) {
			questions[i], questions[j] = questions[j], questions[i]
		})
	}
	questions = questions[:event.JumlahSoal]
	assignments := make([]domain.PesertaSoal, 0, len(questions))
	for i := range questions {
		optionIDs := make([]string, len(questions[i].Opsi))
		for j := range questions[i].Opsi {
			optionIDs[j] = questions[i].Opsi[j].ID
		}
		if event.AcakOpsi {
			seed, seedErr := randomSeed()
			if seedErr != nil {
				return nil, seedErr
			}
			mathrand.New(mathrand.NewSource(seed)).Shuffle(len(optionIDs), func(i, j int) {
				optionIDs[i], optionIDs[j] = optionIDs[j], optionIDs[i]
			})
		}
		optionOrder, marshalErr := json.Marshal(optionIDs)
		if marshalErr != nil {
			return nil, marshalErr
		}
		assignments = append(assignments, domain.PesertaSoal{
			SoalID: questions[i].ID, Urutan: i + 1, UrutanOpsi: string(optionOrder),
		})
	}
	if err := u.repo.SaveQuestionSet(ctx, participant.ID, assignments); err != nil {
		return nil, err
	}
	participant, attemptQuestions, answers, err := u.repo.LoadAttempt(ctx, participant.ID)
	if err != nil {
		return nil, err
	}
	attempt := &loadedAttempt{Questions: attemptQuestions, Answers: answers}
	return u.buildAttempt(event, participant, attempt, deadline)
}

func randomSeed() (int64, error) {
	var data [8]byte
	if _, err := rand.Read(data[:]); err != nil {
		return 0, fmt.Errorf("gagal membuat urutan soal acak: %w", err)
	}
	return int64(binary.LittleEndian.Uint64(data[:])), nil
}

type loadedAttempt struct {
	Questions []domain.PesertaSoal
	Answers   []domain.JawabanSiswa
}

func attemptDeadline(event *domain.EventUjian, startedAt *time.Time, extraSeconds int) time.Time {
	deadline := startedAt.Add(time.Duration(event.DurasiMenit)*time.Minute + time.Duration(extraSeconds)*time.Second)
	if event.JadwalSelesai.Before(deadline) {
		return event.JadwalSelesai
	}
	return deadline
}

func (u *examUsecase) buildAttempt(event *domain.EventUjian, participant *domain.EventPeserta, attempt *loadedAttempt, deadline time.Time) (*ExamAttemptResponse, error) {
	answerByQuestion := make(map[string]string, len(attempt.Answers))
	for _, answer := range attempt.Answers {
		answerByQuestion[answer.SoalID] = answer.Jawaban
	}
	result := &ExamAttemptResponse{
		EventID: event.ID, Status: participant.Status, WaktuMulai: participant.WaktuMulai,
		BatasWaktu: deadline, NavigasiSoal: event.NavigasiSoal,
		Soal: make([]ExamQuestionResponse, 0, len(attempt.Questions)),
	}
	for _, question := range attempt.Questions {
		if question.Soal == nil {
			continue
		}
		item := ExamQuestionResponse{
			ID: question.Soal.ID, Tipe: question.Soal.Tipe, Konten: question.Soal.Konten,
			TingkatKesulitan: question.Soal.TingkatKesulitan, BobotPoin: question.Soal.BobotPoin,
			MediaURL: question.Soal.MediaURL, Jawaban: answerByQuestion[question.Soal.ID],
		}
		var optionIDs []string
		if err := json.Unmarshal([]byte(question.UrutanOpsi), &optionIDs); err != nil {
			return nil, fmt.Errorf("urutan opsi soal %s tidak valid: %w", question.Soal.ID, err)
		}
		optionsByID := make(map[string]domain.OpsiJawaban, len(question.Soal.Opsi))
		for _, option := range question.Soal.Opsi {
			optionsByID[option.ID] = option
		}
		for i, optionID := range optionIDs {
			option, ok := optionsByID[optionID]
			if !ok {
				continue
			}
			item.Opsi = append(item.Opsi, QuestionOptionResponse{ID: option.ID, Konten: option.Konten, Urutan: i + 1})
		}
		result.Soal = append(result.Soal, item)
	}
	return result, nil
}

func (u *examUsecase) SaveAnswer(ctx context.Context, eventID, userID string, req AnswerRequest, now time.Time) error {
	participant, questions, _, event, err := u.loadStudentAttempt(ctx, eventID, userID)
	if err != nil {
		return err
	}
	if participant.Status == domain.StatusPesertaSelesai {
		return ErrAttemptFinished
	}
	if participant.Status != domain.StatusPesertaMengerjakan || participant.WaktuMulai == nil {
		return ErrAttemptNotStarted
	}
	if !now.Before(attemptDeadline(event, participant.WaktuMulai, participant.TambahanWaktuDetik)) {
		if _, err := u.submitParticipant(ctx, participant.ID, now, false); err != nil {
			return err
		}
		return ErrAttemptFinished
	}
	var selected *domain.PesertaSoal
	for i := range questions {
		if questions[i].SoalID == req.SoalID {
			selected = &questions[i]
			break
		}
	}
	if selected == nil || selected.Soal == nil {
		return errors.New("soal tidak termasuk dalam ujian peserta")
	}
	answer := domain.JawabanSiswa{
		EventPesertaID: participant.ID, SoalID: selected.SoalID,
		Jawaban: req.Jawaban, AnsweredAt: now,
	}
	isCorrect, points := scoreAnswer(*selected.Soal, req.Jawaban)
	if selected.Soal.Tipe != domain.TipeSoalEssay {
		answer.IsCorrect = &isCorrect
		answer.Poin = points
	}
	if err := u.repo.SaveAnswer(ctx, &answer); err != nil {
		return err
	}
	return nil
}

func (u *examUsecase) loadStudentAttempt(ctx context.Context, eventID, userID string) (*domain.EventPeserta, []domain.PesertaSoal, []domain.JawabanSiswa, *domain.EventUjian, error) {
	participant, err := u.repo.FindParticipant(ctx, eventID, userID)
	if err != nil {
		return nil, nil, nil, nil, err
	}
	if participant == nil {
		return nil, nil, nil, nil, ErrParticipantNotFound
	}
	if participant.Event == nil {
		return nil, nil, nil, nil, ErrEventNotFound
	}
	loadedParticipant, questions, answers, err := u.repo.LoadAttempt(ctx, participant.ID)
	return loadedParticipant, questions, answers, participant.Event, err
}

func scoreAnswer(question domain.Soal, answer string) (bool, float64) {
	switch question.Tipe {
	case domain.TipeSoalPG, domain.TipeSoalBenarSalah:
		for _, option := range question.Opsi {
			if option.ID == strings.TrimSpace(answer) && option.IsCorrect {
				return true, float64(question.BobotPoin)
			}
		}
	case domain.TipeSoalPGKompleks:
		var selected []string
		if json.Unmarshal([]byte(answer), &selected) != nil {
			selected = strings.Split(answer, ",")
		}
		actual := make([]string, 0, len(selected))
		for _, id := range selected {
			if id = strings.TrimSpace(id); id != "" {
				actual = append(actual, id)
			}
		}
		expected := make([]string, 0)
		for _, option := range question.Opsi {
			if option.IsCorrect {
				expected = append(expected, option.ID)
			}
		}
		sort.Strings(actual)
		sort.Strings(expected)
		if len(actual) == len(expected) && equalStrings(actual, expected) {
			return true, float64(question.BobotPoin)
		}
	case domain.TipeSoalIsian:
		normalized := normalizeAnswer(answer)
		for _, option := range question.Opsi {
			if option.IsCorrect && normalizeAnswer(option.Konten) == normalized {
				return true, float64(question.BobotPoin)
			}
		}
	}
	return false, 0
}

func equalStrings(left, right []string) bool {
	if len(left) != len(right) {
		return false
	}
	for i := range left {
		if left[i] != right[i] {
			return false
		}
	}
	return true
}

func normalizeAnswer(value string) string {
	return strings.Map(func(r rune) rune {
		if unicode.IsSpace(r) {
			return -1
		}
		return unicode.ToLower(r)
	}, strings.TrimSpace(value))
}

func (u *examUsecase) Submit(ctx context.Context, eventID, userID string, now time.Time) (*domain.EventPeserta, error) {
	participant, err := u.repo.FindParticipant(ctx, eventID, userID)
	if err != nil {
		return nil, err
	}
	if participant == nil {
		return nil, ErrParticipantNotFound
	}
	if participant.Status == domain.StatusPesertaBelumMulai || participant.WaktuMulai == nil {
		return nil, ErrAttemptNotStarted
	}
	if participant.Status == domain.StatusPesertaDiblokir {
		return nil, ErrAttemptFinished
	}
	if participant.Status == domain.StatusPesertaSelesai {
		participant, _, _, err = u.repo.LoadAttempt(ctx, participant.ID)
		return participant, err
	}
	return u.submitParticipant(ctx, participant.ID, now, false)
}

func (u *examUsecase) ForceSubmit(ctx context.Context, eventID, participantID string, now time.Time, blocked bool) (*domain.EventPeserta, error) {
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return nil, err
	}
	for _, participant := range participants {
		if participant.ID != participantID {
			continue
		}
		if participant.Status == domain.StatusPesertaSelesai ||
			(participant.Status == domain.StatusPesertaDiblokir && participant.WaktuSelesai != nil) {
			return &participant, nil
		}
		if participant.Status != domain.StatusPesertaMengerjakan || participant.WaktuMulai == nil {
			return nil, ErrAttemptNotStarted
		}
		return u.submitParticipant(ctx, participantID, now, blocked)
	}
	return nil, ErrParticipantNotFound
}

func (u *examUsecase) submitParticipant(ctx context.Context, participantID string, now time.Time, blocked bool) (*domain.EventPeserta, error) {
	participant, questions, answers, err := u.repo.LoadAttempt(ctx, participantID)
	if err != nil {
		return nil, err
	}
	score, grades := calculateScore(questions, answers)
	for i := range grades {
		if err := u.repo.SaveAnswer(ctx, &grades[i]); err != nil {
			return nil, err
		}
	}
	finalStatus := domain.StatusPesertaSelesai
	if blocked {
		finalStatus = domain.StatusPesertaDiblokir
	}
	if err := u.repo.CompleteAttempt(ctx, participantID, score, now, finalStatus); err != nil {
		return nil, err
	}
	participant.Status = finalStatus
	participant.Skor = score
	participant.WaktuSelesai = &now
	return participant, nil
}

func calculateScore(questions []domain.PesertaSoal, answers []domain.JawabanSiswa) (float64, []domain.JawabanSiswa) {
	questionByID := make(map[string]domain.Soal, len(questions))
	totalPoints := 0
	for _, item := range questions {
		if item.Soal == nil {
			continue
		}
		questionByID[item.SoalID] = *item.Soal
		totalPoints += item.Soal.BobotPoin
	}
	var earned float64
	updates := make([]domain.JawabanSiswa, 0, len(answers))
	for _, answer := range answers {
		question, ok := questionByID[answer.SoalID]
		if !ok || question.Tipe == domain.TipeSoalEssay {
			continue
		}
		correct, points := scoreAnswer(question, answer.Jawaban)
		answer.IsCorrect = &correct
		answer.Poin = points
		updates = append(updates, answer)
		earned += points
	}
	if totalPoints > 0 {
		earned = earned * 100 / float64(totalPoints)
	}
	return earned, updates
}

func (u *examUsecase) StudentResult(ctx context.Context, eventID, userID string) (*StudentResultResponse, error) {
	participant, questions, answers, event, err := u.loadStudentAttempt(ctx, eventID, userID)
	if err != nil {
		return nil, err
	}
	if participant.Status != domain.StatusPesertaSelesai &&
		!(participant.Status == domain.StatusPesertaDiblokir && participant.WaktuSelesai != nil) {
		return nil, ErrAttemptNotActive
	}
	if !event.TampilkanHasil {
		return nil, errors.New("hasil ujian belum dapat ditampilkan")
	}
	answerByID := make(map[string]domain.JawabanSiswa, len(answers))
	for _, answer := range answers {
		answerByID[answer.SoalID] = answer
	}
	result := &StudentResultResponse{
		EventID: event.ID, EventNama: event.Nama, Status: participant.Status, Skor: participant.Skor,
		WaktuMulai: participant.WaktuMulai, WaktuSelesai: participant.WaktuSelesai,
		Soal: make([]ExamResultQuestion, 0, len(questions)),
	}
	for _, question := range questions {
		if question.Soal == nil {
			continue
		}
		item := ExamResultQuestion{
			ID: question.SoalID, Tipe: question.Soal.Tipe, Konten: question.Soal.Konten,
			BobotPoin: question.Soal.BobotPoin,
		}
		if answer, ok := answerByID[question.SoalID]; ok {
			item.Jawaban = answer.Jawaban
			item.IsCorrect = answer.IsCorrect
			item.Poin = answer.Poin
		}
		result.Soal = append(result.Soal, item)
	}
	return result, nil
}

func (u *examUsecase) GradeEssay(ctx context.Context, eventID, participantID string, req GradeEssayRequest) error {
	event, err := u.GetByID(ctx, eventID)
	if err != nil {
		return err
	}
	participants, err := u.repo.ListParticipants(ctx, eventID)
	if err != nil {
		return err
	}
	found := false
	for _, participant := range participants {
		if participant.ID == participantID {
			found = true
			if participant.Status != domain.StatusPesertaSelesai {
				return errors.New("essay hanya dapat dinilai setelah peserta submit")
			}
			break
		}
	}
	if !found {
		return ErrParticipantNotFound
	}
	if err := u.repo.GradeEssay(ctx, participantID, req.SoalID, req.Poin); err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return errors.New("jawaban essay tidak ditemukan")
		}
		return err
	}
	_, questions, answers, err := u.repo.LoadAttempt(ctx, participantID)
	if err != nil {
		return err
	}
	score, _ := calculateScore(questions, answers)
	var earned float64
	var total int
	pendingEssay := false
	for _, item := range questions {
		if item.Soal == nil {
			continue
		}
		total += item.Soal.BobotPoin
		for _, answer := range answers {
			if answer.SoalID == item.SoalID {
				earned += answer.Poin
				if item.Soal.Tipe == domain.TipeSoalEssay && answer.IsCorrect == nil {
					pendingEssay = true
				}
				break
			}
		}
	}
	if total > 0 {
		score = earned * 100 / float64(total)
	}
	if err := u.repo.RefreshScore(ctx, participantID, score); err != nil {
		return err
	}
	for _, participant := range participants {
		if participant.Status != domain.StatusPesertaSelesai {
			pendingEssay = true
			break
		}
		if participant.ID == participantID {
			continue
		}
		_, questions, answers, loadErr := u.repo.LoadAttempt(ctx, participant.ID)
		if loadErr != nil {
			return loadErr
		}
		for _, question := range questions {
			if question.Soal == nil || question.Soal.Tipe != domain.TipeSoalEssay {
				continue
			}
			for _, answer := range answers {
				if answer.SoalID == question.SoalID && answer.IsCorrect == nil {
					pendingEssay = true
					break
				}
			}
			if pendingEssay {
				break
			}
		}
		if pendingEssay {
			break
		}
	}
	if !pendingEssay {
		return u.repo.SetEventStatus(ctx, event.ID, domain.StatusUjianGraded)
	}
	return nil
}

func (u *examUsecase) Results(ctx context.Context, eventID string) ([]domain.EventPeserta, error) {
	if _, err := u.GetByID(ctx, eventID); err != nil {
		return nil, err
	}
	return u.repo.ListParticipants(ctx, eventID)
}
