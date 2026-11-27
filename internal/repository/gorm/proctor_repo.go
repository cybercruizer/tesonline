package gorm

import (
	"context"
	"errors"
	"time"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

var ErrInvalidProctorState = errors.New("peserta tidak dapat diubah pada status saat ini")

type ProctorRepository interface {
	CanProctor(context.Context, string, string) (bool, error)
	ProctorRoomScope(context.Context, string, string) ([]string, bool, error)
	ParticipantForUser(context.Context, string, string) (*domain.EventPeserta, error)
	RecordViolation(context.Context, string, domain.TipeViolation, time.Time, int) (*domain.EventPeserta, error)
	ListViolations(context.Context, string) ([]domain.ViolationLog, error)
	ListParticipants(context.Context, string) ([]domain.EventPeserta, error)
	ListRooms(context.Context, string) ([]domain.RuangUjian, error)
	BlockParticipant(context.Context, string, string, time.Time, string) (*domain.EventPeserta, error)
	UnblockParticipant(context.Context, string, string, time.Time, string) (*domain.EventPeserta, error)
	ExtendParticipantTime(context.Context, string, int) (*domain.EventPeserta, error)
}

type proctorRepository struct {
	db *gorm.DB
}

func NewProctorRepository(db *gorm.DB) ProctorRepository {
	return &proctorRepository{db: db}
}

func (r *proctorRepository) CanProctor(ctx context.Context, eventID, userID string) (bool, error) {
	var count int64
	err := r.db.WithContext(ctx).Table("event_pengawas").
		Joins("JOIN guru_profiles ON guru_profiles.id = event_pengawas.guru_id").
		Where("event_pengawas.event_id = ? AND guru_profiles.user_id = ?", eventID, userID).
		Count(&count).Error
	return count > 0, err
}

func (r *proctorRepository) ProctorRoomScope(ctx context.Context, eventID, userID string) ([]string, bool, error) {
	type assignment struct {
		RuangID *string `gorm:"column:ruang_id"`
	}
	var assignments []assignment
	err := r.db.WithContext(ctx).Table("event_pengawas").
		Select("event_pengawas.ruang_id").
		Joins("JOIN guru_profiles ON guru_profiles.id = event_pengawas.guru_id").
		Where("event_pengawas.event_id = ? AND guru_profiles.user_id = ?", eventID, userID).
		Find(&assignments).Error
	if err != nil {
		return nil, false, err
	}
	if len(assignments) == 0 {
		return nil, false, nil
	}
	rooms := make([]string, 0, len(assignments))
	for _, item := range assignments {
		if item.RuangID == nil {
			return nil, true, nil
		}
		rooms = append(rooms, *item.RuangID)
	}
	return rooms, false, nil
}

func (r *proctorRepository) ParticipantForUser(ctx context.Context, eventID, userID string) (*domain.EventPeserta, error) {
	var profile domain.SiswaProfile
	if err := r.db.WithContext(ctx).First(&profile, "user_id = ?", userID).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	var participant domain.EventPeserta
	err := r.db.WithContext(ctx).Preload("Event").
		Preload("Siswa.User").
		Preload("Ruang").
		First(&participant, "event_id = ? AND siswa_id = ?", eventID, profile.ID).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &participant, nil
}

func (r *proctorRepository) RecordViolation(ctx context.Context, participantID string, violationType domain.TipeViolation, now time.Time, duration int) (*domain.EventPeserta, error) {
	var participant domain.EventPeserta
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Event").First(&participant, "id = ?", participantID).Error; err != nil {
			return err
		}
		if participant.Status != domain.StatusPesertaMengerjakan {
			return ErrInvalidProctorState
		}
		log := domain.ViolationLog{
			EventPesertaID: participantID, Tipe: violationType, Waktu: now, DurasiDetik: duration,
		}
		if err := tx.Create(&log).Error; err != nil {
			return err
		}
		if violationType == domain.ViolationTabLeave || violationType == domain.ViolationBlur {
			if err := tx.Model(&domain.EventPeserta{}).Where("id = ?", participantID).
				UpdateColumn("total_violations", gorm.Expr("total_violations + ?", 1)).Error; err != nil {
				return err
			}
			participant.TotalViolations++
		}
		return nil
	})
	return &participant, err
}

func (r *proctorRepository) ListViolations(ctx context.Context, eventID string) ([]domain.ViolationLog, error) {
	var participantIDs []string
	if err := r.db.WithContext(ctx).Model(&domain.EventPeserta{}).
		Where("event_id = ?", eventID).Pluck("id", &participantIDs).Error; err != nil {
		return nil, err
	}
	if len(participantIDs) == 0 {
		return []domain.ViolationLog{}, nil
	}
	var violations []domain.ViolationLog
	err := r.db.WithContext(ctx).
		Where("event_peserta_id IN ?", participantIDs).
		Preload("EventPeserta.Siswa.User").
		Preload("EventPeserta.Ruang").
		Order("waktu DESC").
		Find(&violations).Error
	return violations, err
}

func (r *proctorRepository) ListParticipants(ctx context.Context, eventID string) ([]domain.EventPeserta, error) {
	var participants []domain.EventPeserta
	err := r.db.WithContext(ctx).
		Preload("Event").
		Preload("Siswa.User").
		Preload("Siswa.Kelas").
		Preload("Ruang").
		Where("event_id = ?", eventID).
		Order("created_at ASC").Find(&participants).Error
	return participants, err
}

func (r *proctorRepository) ListRooms(ctx context.Context, eventID string) ([]domain.RuangUjian, error) {
	var roomIDs []string
	if err := r.db.WithContext(ctx).Model(&domain.EventPeserta{}).
		Where("event_id = ? AND ruang_id IS NOT NULL", eventID).
		Distinct().Pluck("ruang_id", &roomIDs).Error; err != nil {
		return nil, err
	}
	if len(roomIDs) == 0 {
		return []domain.RuangUjian{}, nil
	}
	var rooms []domain.RuangUjian
	err := r.db.WithContext(ctx).Where("id IN ?", roomIDs).Order("nama ASC").Find(&rooms).Error
	return rooms, err
}

func (r *proctorRepository) BlockParticipant(ctx context.Context, participantID, eventID string, now time.Time, reason string) (*domain.EventPeserta, error) {
	var participant domain.EventPeserta
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Siswa.User").Where("id = ? AND event_id = ?", participantID, eventID).First(&participant).Error; err != nil {
			return err
		}
		if participant.Status == domain.StatusPesertaSelesai ||
			(participant.Status == domain.StatusPesertaDiblokir && participant.WaktuSelesai != nil) {
			return ErrInvalidProctorState
		}
		if err := tx.Model(&participant).Update("status", domain.StatusPesertaDiblokir).Error; err != nil {
			return err
		}
		return tx.Create(&domain.ViolationLog{
			EventPesertaID: participant.ID, Tipe: domain.ViolationBlocked, Waktu: now, Keterangan: reason,
		}).Error
	})
	if err != nil {
		return nil, err
	}
	participant.Status = domain.StatusPesertaDiblokir
	return &participant, nil
}

func (r *proctorRepository) UnblockParticipant(ctx context.Context, participantID, eventID string, now time.Time, reason string) (*domain.EventPeserta, error) {
	var participant domain.EventPeserta
	err := r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Preload("Siswa.User").Where("id = ? AND event_id = ?", participantID, eventID).First(&participant).Error; err != nil {
			return err
		}
		if participant.Status != domain.StatusPesertaDiblokir {
			return ErrInvalidProctorState
		}
		if participant.WaktuSelesai != nil {
			return ErrInvalidProctorState
		}
		status := domain.StatusPesertaBelumMulai
		if participant.WaktuMulai != nil {
			status = domain.StatusPesertaMengerjakan
		}
		if err := tx.Model(&participant).Update("status", status).Error; err != nil {
			return err
		}
		if err := tx.Create(&domain.ViolationLog{
			EventPesertaID: participant.ID, Tipe: domain.ViolationUnblocked, Waktu: now, Keterangan: reason,
		}).Error; err != nil {
			return err
		}
		participant.Status = status
		return nil
	})
	return &participant, err
}

func (r *proctorRepository) ExtendParticipantTime(ctx context.Context, participantID string, seconds int) (*domain.EventPeserta, error) {
	result := r.db.WithContext(ctx).Model(&domain.EventPeserta{}).
		Where("id = ? AND status IN ?", participantID, []domain.StatusPeserta{domain.StatusPesertaBelumMulai, domain.StatusPesertaMengerjakan}).
		UpdateColumn("tambahan_waktu_detik", gorm.Expr("tambahan_waktu_detik + ?", seconds))
	if result.Error != nil {
		return nil, result.Error
	}
	if result.RowsAffected == 0 {
		return nil, ErrInvalidProctorState
	}
	var participant domain.EventPeserta
	err := r.db.WithContext(ctx).Preload("Event").Preload("Siswa.User").Preload("Ruang").
		First(&participant, "id = ?", participantID).Error
	return &participant, err
}
