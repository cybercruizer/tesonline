package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type BankSoalFilter struct {
	MapelID   string
	CreatedBy string
	Search    string
	Page      int64
	Limit     int64
}

type BankSoalRepository interface {
	Create(ctx context.Context, bs *domain.BankSoal) error
	FindByID(ctx context.Context, id string) (*domain.BankSoal, error)
	FindAll(ctx context.Context, filter BankSoalFilter) ([]domain.BankSoal, int64, error)
	Update(ctx context.Context, bs *domain.BankSoal) error
	Delete(ctx context.Context, id string) error
	CountSoal(ctx context.Context, bankSoalID string) (int64, error)
}

type bankSoalRepository struct {
	db *gorm.DB
}

func NewBankSoalRepository(db *gorm.DB) BankSoalRepository {
	return &bankSoalRepository{db: db}
}

func (r *bankSoalRepository) Create(ctx context.Context, bs *domain.BankSoal) error {
	return r.db.WithContext(ctx).Create(bs).Error
}

func (r *bankSoalRepository) FindByID(ctx context.Context, id string) (*domain.BankSoal, error) {
	var bs domain.BankSoal
	err := r.db.WithContext(ctx).
		Preload("Mapel").
		First(&bs, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &bs, nil
}

func (r *bankSoalRepository) FindAll(ctx context.Context, filter BankSoalFilter) ([]domain.BankSoal, int64, error) {
	var list []domain.BankSoal
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.BankSoal{})

	if filter.MapelID != "" {
		query = query.Where("mapel_id = ?", filter.MapelID)
	}

	if filter.CreatedBy != "" {
		query = query.Where("created_by = ?", filter.CreatedBy)
	}

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("nama LIKE ? OR deskripsi LIKE ?", searchTerm, searchTerm)
	}

	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	if filter.Limit <= 0 {
		filter.Limit = 10
	}
	if filter.Page <= 0 {
		filter.Page = 1
	}

	offset := (filter.Page - 1) * filter.Limit

	err := query.
		Preload("Mapel").
		Order("created_at DESC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *bankSoalRepository) Update(ctx context.Context, bs *domain.BankSoal) error {
	return r.db.WithContext(ctx).Save(bs).Error
}

func (r *bankSoalRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		// Delete soals and opsi in cascade
		var soals []domain.Soal
		if err := tx.Where("bank_soal_id = ?", id).Find(&soals).Error; err != nil {
			return err
		}
		for _, s := range soals {
			_ = tx.Where("soal_id = ?", s.ID).Delete(&domain.OpsiJawaban{}).Error
		}
		_ = tx.Where("bank_soal_id = ?", id).Delete(&domain.Soal{}).Error
		return tx.Delete(&domain.BankSoal{}, "id = ?", id).Error
	})
}

func (r *bankSoalRepository) CountSoal(ctx context.Context, bankSoalID string) (int64, error) {
	var count int64
	err := r.db.WithContext(ctx).Model(&domain.Soal{}).Where("bank_soal_id = ?", bankSoalID).Count(&count).Error
	return count, err
}
