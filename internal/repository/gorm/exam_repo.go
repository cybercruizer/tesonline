package gorm

import (
	"context"
	"errors"
	"fmt"
	"time"

	"tesonline/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

type EventFilter struct {
	Status    domain.StatusUjian
	CreatedBy string
	Page      int64
	Limit     int64
}

type KelasAssignment struct {
	KelasID string  `json:"kelas_id"`
	RuangID *string `json:"ruang_id,omitempty"`
}

type PengawasAssignment struct {
	GuruID  string  `json:"guru_id"`
	RuangID *string `json:"ruang_id,omitempty"`
}

type ExamRepository interface {
	CreateEvent(context.Context, *domain.EventUjian, []KelasAssignment, []PengawasAssignment) error
	FindEvent(context.Context, string) (*domain.EventUjian, error)
	FindEvents(context.Context, EventFilter) ([]domain.EventUjian, int64, error)
	UpdateEvent(context.Context, *domain.EventUjian, []KelasAssignment, []PengawasAssignment) error
	DeleteEvent(context.Context, string) error
	SetEventStatus(context.Context, string, domain.StatusUjian) error
	FindStudentEvents(context.Context, string) ([]domain.EventUjian, error)
	FindStudentProfile(context.Context, string) (*domain.SiswaProfile, error)
	FindParticipant(context.Context, string, string) (*domain.EventPeserta, error)
	BeginParticipant(context.Context, string, time.Time) error
	FindQuestions(context.Context, string) ([]domain.Soal, error)
	SaveQuestionSet(context.Context, string, []domain.PesertaSoal) error
	LoadAttempt(context.Context, string) (*domain.EventPeserta, []domain.PesertaSoal, []domain.JawabanSiswa, error)
	SaveAnswer(context.Context, *domain.JawabanSiswa) error
	CompleteAttempt(context.Context, string, float64, time.Time, domain.StatusPeserta) error
	ListParticipants(context.Context, string) ([]domain.EventPeserta, error)
	GradeEssay(context.Context, string, string, float64) error
	RefreshScore(context.Context, string, float64) error
}

type examRepository struct {
	db *gorm.DB
}

func NewExamRepository(db *gorm.DB) ExamRepository {
	return &examRepository{db: db}
}

func (r *examRepository) CreateEvent(ctx context.Context, event *domain.EventUjian, kelas []KelasAssignment, pengawas []PengawasAssignment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := validateEventReferences(tx, event, kelas, pengawas); err != nil {
			return err
		}
		if err := tx.Create(event).Error; err != nil {
			return err
		}
		return replaceAssignments(tx, event, kelas, pengawas)
	})
}

func validateEventReferences(tx *gorm.DB, event *domain.EventUjian, kelas []KelasAssignment, pengawas []PengawasAssignment) error {
	var bank domain.BankSoal
	if err := tx.First(&bank, "id = ?", event.BankSoalID).Error; err != nil {
		return err
	}
	if bank.MapelID != event.MapelID {
		return fmt.Errorf("bank soal tidak terhubung dengan mata pelajaran")
	}
	var questionCount int64
	if err := tx.Model(&domain.Soal{}).Where("bank_soal_id = ?", event.BankSoalID).Count(&questionCount).Error; err != nil {
		return err
	}
	if int64(event.JumlahSoal) > questionCount {
		return fmt.Errorf("jumlah soal melebihi soal yang tersedia")
	}
	roomCounts := make(map[string]int64)
	seenClasses := make(map[string]struct{}, len(kelas))
	for _, assignment := range kelas {
		if _, exists := seenClasses[assignment.KelasID]; exists {
			return fmt.Errorf("kelas %s terdaftar lebih dari satu kali", assignment.KelasID)
		}
		seenClasses[assignment.KelasID] = struct{}{}
		var class domain.Kelas
		if err := tx.First(&class, "id = ?", assignment.KelasID).Error; err != nil {
			return err
		}
		if assignment.RuangID != nil {
			var room domain.RuangUjian
			if err := tx.First(&room, "id = ? AND is_active = ?", *assignment.RuangID, true).Error; err != nil {
				return fmt.Errorf("ruang ujian %s tidak ditemukan atau tidak aktif", *assignment.RuangID)
			}
			var students int64
			if err := tx.Model(&domain.SiswaProfile{}).Where("kelas_id = ?", assignment.KelasID).Count(&students).Error; err != nil {
				return err
			}
			roomCounts[*assignment.RuangID] += students
		}
	}
	for roomID, students := range roomCounts {
		var room domain.RuangUjian
		if err := tx.First(&room, "id = ?", roomID).Error; err != nil {
			return err
		}
		if room.Kapasitas > 0 && students > int64(room.Kapasitas) {
			return fmt.Errorf("jumlah peserta melebihi kapasitas ruang %s", room.Nama)
		}
	}
	for _, assignment := range pengawas {
		var guru domain.GuruProfile
		err := tx.Where("id = ? OR user_id = ?", assignment.GuruID, assignment.GuruID).First(&guru).Error
		if err != nil {
			return fmt.Errorf("pengawas %s tidak ditemukan", assignment.GuruID)
		}
		if assignment.RuangID != nil {
			var count int64
			if err := tx.Model(&domain.RuangUjian{}).Where("id = ? AND is_active = ?", *assignment.RuangID, true).Count(&count).Error; err != nil {
				return err
			}
			if count == 0 {
				return fmt.Errorf("ruang ujian %s tidak ditemukan atau tidak aktif", *assignment.RuangID)
			}
		}
	}
	return nil
}

func replaceAssignments(tx *gorm.DB, event *domain.EventUjian, kelas []KelasAssignment, pengawas []PengawasAssignment) error {
	if err := tx.Where("event_id = ?", event.ID).Delete(&domain.EventKelas{}).Error; err != nil {
		return err
	}
	if err := tx.Where("event_id = ?", event.ID).Delete(&domain.EventPengawas{}).Error; err != nil {
		return err
	}
	if err := tx.Unscoped().Where("event_id = ?", event.ID).Delete(&domain.EventPeserta{}).Error; err != nil {
		return err
	}

	studentIDs := make(map[string]*string)
	for _, assignment := range kelas {
		if err := tx.Create(&domain.EventKelas{EventID: event.ID, KelasID: assignment.KelasID, RuangID: assignment.RuangID}).Error; err != nil {
			return err
		}
		var profiles []domain.SiswaProfile
		if err := tx.Where("kelas_id = ?", assignment.KelasID).Find(&profiles).Error; err != nil {
			return err
		}
		for _, profile := range profiles {
			studentIDs[profile.ID] = assignment.RuangID
		}
	}
	for studentID, roomID := range studentIDs {
		if err := tx.Create(&domain.EventPeserta{EventID: event.ID, SiswaID: studentID, RuangID: roomID, Status: domain.StatusPesertaBelumMulai}).Error; err != nil {
			return err
		}
	}
	for _, assignment := range pengawas {
		var guru domain.GuruProfile
		if err := tx.Where("id = ? OR user_id = ?", assignment.GuruID, assignment.GuruID).First(&guru).Error; err != nil {
			return err
		}
		if err := tx.Create(&domain.EventPengawas{EventID: event.ID, GuruID: guru.ID, RuangID: assignment.RuangID}).Error; err != nil {
			return err
		}
	}
	return nil
}

func (r *examRepository) FindEvent(ctx context.Context, id string) (*domain.EventUjian, error) {
	var event domain.EventUjian
	err := r.db.WithContext(ctx).
		Preload("Mapel").
		Preload("BankSoal").
		Preload("Kelas.Kelas").
		Preload("Pengawas.Guru.User").
		Preload("Pengawas.Ruang").
		Preload("Pesertas.Siswa.User").
		Preload("Pesertas.Ruang").
		First(&event, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &event, nil
}

func (r *examRepository) FindEvents(ctx context.Context, filter EventFilter) ([]domain.EventUjian, int64, error) {
	var events []domain.EventUjian
	var total int64
	query := r.db.WithContext(ctx).Model(&domain.EventUjian{})
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.CreatedBy != "" {
		query = query.Where("created_by = ?", filter.CreatedBy)
	}
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}
	if filter.Limit <= 0 || filter.Limit > 100 {
		filter.Limit = 10
	}
	err := query.Preload("Mapel").Preload("BankSoal").
		Order("jadwal_mulai DESC").
		Offset(int((filter.Page - 1) * filter.Limit)).Limit(int(filter.Limit)).Find(&events).Error
	return events, total, err
}

func (r *examRepository) UpdateEvent(ctx context.Context, event *domain.EventUjian, kelas []KelasAssignment, pengawas []PengawasAssignment) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current domain.EventUjian
		if err := tx.First(&current, "id = ?", event.ID).Error; err != nil {
			return err
		}
		if current.Status != domain.StatusUjianDraft && current.Status != domain.StatusUjianScheduled {
			return fmt.Errorf("event tidak dapat diubah setelah ujian dimulai")
		}
		if err := validateEventReferences(tx, event, kelas, pengawas); err != nil {
			return err
		}
		if err := tx.Model(&domain.EventUjian{}).Where("id = ?", event.ID).Updates(map[string]interface{}{
			"nama": event.Nama, "mapel_id": event.MapelID, "bank_soal_id": event.BankSoalID,
			"jumlah_soal": event.JumlahSoal, "durasi_menit": event.DurasiMenit,
			"jadwal_mulai": event.JadwalMulai, "jadwal_selesai": event.JadwalSelesai,
			"acak_soal": event.AcakSoal, "acak_opsi": event.AcakOpsi,
			"tampilkan_hasil": event.TampilkanHasil, "navigasi_soal": event.NavigasiSoal,
			"toleransi_tab_switch": event.ToleransiTabSwitch,
		}).Error; err != nil {
			return err
		}
		if kelas == nil && pengawas == nil {
			return nil
		}
		return replaceAssignments(tx, event, kelas, pengawas)
	})
}

func (r *examRepository) DeleteEvent(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var event domain.EventUjian
		if err := tx.First(&event, "id = ?", id).Error; err != nil {
			return err
		}
		if event.Status != domain.StatusUjianDraft {
			return fmt.Errorf("hanya event draft yang dapat dihapus")
		}
		var participantIDs []string
		if err := tx.Model(&domain.EventPeserta{}).Where("event_id = ?", id).Pluck("id", &participantIDs).Error; err != nil {
			return err
		}
		if len(participantIDs) > 0 {
			if err := tx.Unscoped().Where("event_peserta_id IN ?", participantIDs).Delete(&domain.JawabanSiswa{}).Error; err != nil {
				return err
			}
			if err := tx.Unscoped().Where("event_peserta_id IN ?", participantIDs).Delete(&domain.PesertaSoal{}).Error; err != nil {
				return err
			}
			if err := tx.Unscoped().Where("event_peserta_id IN ?", participantIDs).Delete(&domain.ViolationLog{}).Error; err != nil {
				return err
			}
		}
		if err := tx.Unscoped().Where("event_id = ?", id).Delete(&domain.EventPeserta{}).Error; err != nil {
			return err
		}
		if err := tx.Where("event_id = ?", id).Delete(&domain.EventKelas{}).Error; err != nil {
			return err
		}
		if err := tx.Where("event_id = ?", id).Delete(&domain.EventPengawas{}).Error; err != nil {
			return err
		}
		return tx.Delete(&event).Error
	})
}

func (r *examRepository) SetEventStatus(ctx context.Context, id string, status domain.StatusUjian) error {
	return r.db.WithContext(ctx).Model(&domain.EventUjian{}).Where("id = ?", id).Update("status", status).Error
}

func (r *examRepository) FindStudentProfile(ctx context.Context, userID string) (*domain.SiswaProfile, error) {
	var profile domain.SiswaProfile
	err := r.db.WithContext(ctx).Preload("Kelas").First(&profile, "user_id = ?", userID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}

func (r *examRepository) FindStudentEvents(ctx context.Context, userID string) ([]domain.EventUjian, error) {
	profile, err := r.FindStudentProfile(ctx, userID)
	if err != nil || profile == nil {
		return nil, err
	}
	var participants []domain.EventPeserta
	activeEvents := r.db.WithContext(ctx).Model(&domain.EventUjian{}).
		Select("id").Where("status <> ?", domain.StatusUjianDraft)
	err = r.db.WithContext(ctx).Preload("Event.Mapel").
		Preload("Event.BankSoal").
		Where("siswa_id = ? AND event_id IN (?)", profile.ID, activeEvents).
		Order("created_at DESC").Find(&participants).Error
	if err != nil {
		return nil, err
	}
	events := make([]domain.EventUjian, 0, len(participants))
	for _, participant := range participants {
		if participant.Event != nil {
			event := participant.Event
			participant.Event = nil
			event.Pesertas = []domain.EventPeserta{participant}
			events = append(events, *event)
		}
	}
	return events, nil
}

func (r *examRepository) FindParticipant(ctx context.Context, eventID, userID string) (*domain.EventPeserta, error) {
	var profile domain.SiswaProfile
	if err := r.db.WithContext(ctx).First(&profile, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var participant domain.EventPeserta
	err := r.db.WithContext(ctx).Preload("Event").
		First(&participant, "event_id = ? AND siswa_id = ?", eventID, profile.ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &participant, nil
}

func (r *examRepository) BeginParticipant(ctx context.Context, participantID string, now time.Time) error {
	result := r.db.WithContext(ctx).Model(&domain.EventPeserta{}).
		Where("id = ? AND status = ?", participantID, domain.StatusPesertaBelumMulai).
		Updates(map[string]interface{}{
			"status": domain.StatusPesertaMengerjakan, "waktu_mulai": now,
		})
	if result.Error != nil {
		return result.Error
	}
	if result.RowsAffected > 0 {
		return nil
	}
	var participant domain.EventPeserta
	if err := r.db.WithContext(ctx).First(&participant, "id = ?", participantID).Error; err != nil {
		return err
	}
	if participant.Status == domain.StatusPesertaMengerjakan {
		return nil
	}
	return fmt.Errorf("peserta tidak dapat memulai ujian dengan status %s", participant.Status)
}

func (r *examRepository) FindQuestions(ctx context.Context, bankID string) ([]domain.Soal, error) {
	var questions []domain.Soal
	err := r.db.WithContext(ctx).Where("bank_soal_id = ?", bankID).
		Preload("Opsi", func(db *gorm.DB) *gorm.DB { return db.Order("urutan ASC, id ASC") }).
		Order("created_at ASC, id ASC").Find(&questions).Error
	return questions, err
}

func (r *examRepository) SaveQuestionSet(ctx context.Context, participantID string, questions []domain.PesertaSoal) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var existing int64
		if err := tx.Model(&domain.PesertaSoal{}).Where("event_peserta_id = ?", participantID).Count(&existing).Error; err != nil {
			return err
		}
		if existing > 0 {
			return nil
		}
		for i := range questions {
			questions[i].EventPesertaID = participantID
			if err := tx.Create(&questions[i]).Error; err != nil {
				return err
			}
		}
		return nil
	})
}

func (r *examRepository) LoadAttempt(ctx context.Context, participantID string) (*domain.EventPeserta, []domain.PesertaSoal, []domain.JawabanSiswa, error) {
	var participant domain.EventPeserta
	if err := r.db.WithContext(ctx).Preload("Event").First(&participant, "id = ?", participantID).Error; err != nil {
		return nil, nil, nil, err
	}
	var questions []domain.PesertaSoal
	if err := r.db.WithContext(ctx).
		Preload("Soal.Opsi", func(db *gorm.DB) *gorm.DB { return db.Order("urutan ASC, id ASC") }).
		Where("event_peserta_id = ?", participantID).Order("urutan ASC").Find(&questions).Error; err != nil {
		return nil, nil, nil, err
	}
	var answers []domain.JawabanSiswa
	if err := r.db.WithContext(ctx).Where("event_peserta_id = ?", participantID).Find(&answers).Error; err != nil {
		return nil, nil, nil, err
	}
	return &participant, questions, answers, nil
}

func (r *examRepository) SaveAnswer(ctx context.Context, answer *domain.JawabanSiswa) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var participant domain.EventPeserta
		if err := tx.First(&participant, "id = ?", answer.EventPesertaID).Error; err != nil {
			return err
		}
		if participant.Status != domain.StatusPesertaMengerjakan {
			return fmt.Errorf("peserta tidak sedang mengerjakan ujian")
		}
		return tx.Clauses(clause.OnConflict{
			Columns:   []clause.Column{{Name: "event_peserta_id"}, {Name: "soal_id"}},
			DoUpdates: clause.AssignmentColumns([]string{"jawaban", "is_correct", "poin", "answered_at", "updated_at"}),
		}).Create(answer).Error
	})
}

func (r *examRepository) CompleteAttempt(ctx context.Context, participantID string, score float64, now time.Time, finalStatus domain.StatusPeserta) error {
	if finalStatus != domain.StatusPesertaSelesai && finalStatus != domain.StatusPesertaDiblokir {
		return fmt.Errorf("status akhir ujian tidak valid")
	}
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		result := tx.Model(&domain.EventPeserta{}).Where("id = ? AND status = ?", participantID,
			domain.StatusPesertaMengerjakan).
			Updates(map[string]interface{}{
				"status": finalStatus, "skor": score, "waktu_selesai": now,
			})
		if result.Error != nil {
			return result.Error
		}
		var participant domain.EventPeserta
		if err := tx.First(&participant, "id = ?", participantID).Error; err != nil {
			return err
		}
		if result.RowsAffected == 0 && (participant.Status == domain.StatusPesertaSelesai || participant.Status == domain.StatusPesertaDiblokir) {
			return nil
		}
		if participant.Status != domain.StatusPesertaSelesai && participant.Status != domain.StatusPesertaDiblokir {
			return fmt.Errorf("peserta tidak dapat menyelesaikan ujian dengan status %s", participant.Status)
		}
		var unfinished int64
		if err := tx.Model(&domain.EventPeserta{}).
			Where("event_id = ? AND status IN ?", participant.EventID, []domain.StatusPeserta{domain.StatusPesertaBelumMulai, domain.StatusPesertaMengerjakan}).
			Count(&unfinished).Error; err != nil {
			return err
		}
		if unfinished == 0 {
			var participantIDs []string
			if err := tx.Model(&domain.EventPeserta{}).Where("event_id = ?", participant.EventID).
				Pluck("id", &participantIDs).Error; err != nil {
				return err
			}
			var unansweredEssayIDs []string
			if len(participantIDs) > 0 {
				var unansweredIDs []string
				if err := tx.Model(&domain.JawabanSiswa{}).
					Where("event_peserta_id IN ? AND is_correct IS NULL", participantIDs).
					Pluck("soal_id", &unansweredIDs).Error; err != nil {
					return err
				}
				if len(unansweredIDs) > 0 {
					if err := tx.Model(&domain.Soal{}).
						Where("id IN ? AND tipe = ?", unansweredIDs, domain.TipeSoalEssay).
						Pluck("id", &unansweredEssayIDs).Error; err != nil {
						return err
					}
				}
			}
			status := domain.StatusUjianGraded
			if len(unansweredEssayIDs) > 0 {
				status = domain.StatusUjianCompleted
			}
			return tx.Model(&domain.EventUjian{}).Where("id = ? AND status != ?", participant.EventID, domain.StatusUjianGraded).
				Update("status", status).Error
		}
		return nil
	})
}

func (r *examRepository) ListParticipants(ctx context.Context, eventID string) ([]domain.EventPeserta, error) {
	var participants []domain.EventPeserta
	err := r.db.WithContext(ctx).
		Preload("Event").
		Preload("Siswa.User").
		Preload("Ruang").
		Preload("Jawaban.Soal").
		Where("event_id = ?", eventID).
		Order("created_at ASC").Find(&participants).Error
	return participants, err
}

func (r *examRepository) GradeEssay(ctx context.Context, participantID, questionID string, points float64) error {
	var answer domain.JawabanSiswa
	if err := r.db.WithContext(ctx).Preload("Soal").
		First(&answer, "event_peserta_id = ? AND soal_id = ?", participantID, questionID).Error; err != nil {
		return err
	}
	if answer.Soal == nil || answer.Soal.Tipe != domain.TipeSoalEssay {
		return fmt.Errorf("soal bukan essay")
	}
	if points < 0 || points > float64(answer.Soal.BobotPoin) {
		return fmt.Errorf("nilai harus berada di antara 0 dan bobot soal")
	}
	correct := points == float64(answer.Soal.BobotPoin)
	answer.IsCorrect = &correct
	answer.Poin = points
	return r.db.WithContext(ctx).Save(&answer).Error
}

func (r *examRepository) RefreshScore(ctx context.Context, participantID string, score float64) error {
	return r.db.WithContext(ctx).Model(&domain.EventPeserta{}).
		Where("id = ?", participantID).Update("skor", score).Error
}
