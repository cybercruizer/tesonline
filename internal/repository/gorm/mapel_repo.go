package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type MapelFilter struct {
	JurusanID string
	Kelompok  string
	Search    string
	Page      int64
	Limit     int64
}

type MapelRepository interface {
	Create(ctx context.Context, m *domain.Mapel, jurusanIDs []string, guruIDs []string) error
	FindByID(ctx context.Context, id string) (*domain.Mapel, error)
	FindByKode(ctx context.Context, kode string) (*domain.Mapel, error)
	FindAll(ctx context.Context, filter MapelFilter) ([]domain.Mapel, int64, error)
	Update(ctx context.Context, m *domain.Mapel, jurusanIDs []string, guruIDs []string) error
	Delete(ctx context.Context, id string) error
}

type mapelRepository struct {
	db *gorm.DB
}

func NewMapelRepository(db *gorm.DB) MapelRepository {
	return &mapelRepository{db: db}
}

func (r *mapelRepository) Create(ctx context.Context, m *domain.Mapel, jurusanIDs []string, guruIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(m).Error; err != nil {
			return err
		}

		if len(jurusanIDs) > 0 {
			var jurusans []domain.Jurusan
			if err := tx.Where("id IN ?", jurusanIDs).Find(&jurusans).Error; err != nil {
				return err
			}
			if err := tx.Model(m).Association("Jurusans").Replace(&jurusans); err != nil {
				return err
			}
		}

		if len(guruIDs) > 0 {
			var gurus []domain.GuruProfile
			if err := tx.Where("id IN ? OR user_id IN ?", guruIDs, guruIDs).Find(&gurus).Error; err != nil {
				return err
			}
			if err := tx.Model(m).Association("Gurus").Replace(&gurus); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *mapelRepository) FindByID(ctx context.Context, id string) (*domain.Mapel, error) {
	var m domain.Mapel
	err := r.db.WithContext(ctx).
		Preload("Jurusans").
		Preload("Gurus.User").
		First(&m, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *mapelRepository) FindByKode(ctx context.Context, kode string) (*domain.Mapel, error) {
	var m domain.Mapel
	err := r.db.WithContext(ctx).First(&m, "kode = ?", kode).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &m, nil
}

func (r *mapelRepository) FindAll(ctx context.Context, filter MapelFilter) ([]domain.Mapel, int64, error) {
	var list []domain.Mapel
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Mapel{})

	if filter.Kelompok != "" {
		query = query.Where("kelompok = ?", filter.Kelompok)
	}

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("kode LIKE ? OR nama LIKE ?", searchTerm, searchTerm)
	}

	if filter.JurusanID != "" {
		query = query.Joins("JOIN mapel_jurusans ON mapel_jurusans.mapel_id = mapels.id").
			Where("mapel_jurusans.jurusan_id = ?", filter.JurusanID)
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
		Preload("Jurusans").
		Preload("Gurus.User").
		Order("nama ASC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *mapelRepository) Update(ctx context.Context, m *domain.Mapel, jurusanIDs []string, guruIDs []string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(m).Error; err != nil {
			return err
		}

		if jurusanIDs != nil {
			var jurusans []domain.Jurusan
			if len(jurusanIDs) > 0 {
				if err := tx.Where("id IN ?", jurusanIDs).Find(&jurusans).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(m).Association("Jurusans").Replace(&jurusans); err != nil {
				return err
			}
		}

		if guruIDs != nil {
			var gurus []domain.GuruProfile
			if len(guruIDs) > 0 {
				if err := tx.Where("id IN ? OR user_id IN ?", guruIDs, guruIDs).Find(&gurus).Error; err != nil {
					return err
				}
			}
			if err := tx.Model(m).Association("Gurus").Replace(&gurus); err != nil {
				return err
			}
		}

		return nil
	})
}

func (r *mapelRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var m domain.Mapel
		if err := tx.First(&m, "id = ?", id).Error; err != nil {
			return err
		}
		_ = tx.Model(&m).Association("Jurusans").Clear()
		_ = tx.Model(&m).Association("Gurus").Clear()
		return tx.Delete(&m).Error
	})
}
