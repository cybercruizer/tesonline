package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type KelasFilter struct {
	JurusanID string
	Tingkat   int
	Search    string
	Page      int64
	Limit     int64
}

type KelasRepository interface {
	Create(ctx context.Context, k *domain.Kelas) error
	FindByID(ctx context.Context, id string) (*domain.Kelas, error)
	FindAll(ctx context.Context, filter KelasFilter) ([]domain.Kelas, int64, error)
	Update(ctx context.Context, k *domain.Kelas) error
	Delete(ctx context.Context, id string) error
	FindByName(ctx context.Context, nama string) (*domain.Kelas, error)
}

type kelasRepository struct {
	db *gorm.DB
}

func NewKelasRepository(db *gorm.DB) KelasRepository {
	return &kelasRepository{db: db}
}

func (r *kelasRepository) Create(ctx context.Context, k *domain.Kelas) error {
	return r.db.WithContext(ctx).Create(k).Error
}

func (r *kelasRepository) FindByID(ctx context.Context, id string) (*domain.Kelas, error) {
	var k domain.Kelas
	err := r.db.WithContext(ctx).
		Preload("Jurusan").
		First(&k, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &k, nil
}

func (r *kelasRepository) FindByName(ctx context.Context, nama string) (*domain.Kelas, error) {
	var k domain.Kelas
	err := r.db.WithContext(ctx).
		Preload("Jurusan").
		First(&k, "nama = ?", nama).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &k, nil
}

func (r *kelasRepository) FindAll(ctx context.Context, filter KelasFilter) ([]domain.Kelas, int64, error) {
	var list []domain.Kelas
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Kelas{})

	if filter.JurusanID != "" {
		query = query.Where("jurusan_id = ?", filter.JurusanID)
	}

	if filter.Tingkat > 0 {
		query = query.Where("tingkat = ?", filter.Tingkat)
	}

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("nama LIKE ?", searchTerm)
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
		Preload("Jurusan").
		Order("tingkat ASC, nama ASC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *kelasRepository) Update(ctx context.Context, k *domain.Kelas) error {
	return r.db.WithContext(ctx).Save(k).Error
}

func (r *kelasRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Kelas{}, "id = ?", id).Error
}
