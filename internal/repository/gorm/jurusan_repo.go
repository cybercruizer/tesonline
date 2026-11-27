package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type JurusanFilter struct {
	Search string
	Page   int64
	Limit  int64
}

type JurusanRepository interface {
	Create(ctx context.Context, j *domain.Jurusan) error
	FindByID(ctx context.Context, id string) (*domain.Jurusan, error)
	FindByKode(ctx context.Context, kode string) (*domain.Jurusan, error)
	FindAll(ctx context.Context, filter JurusanFilter) ([]domain.Jurusan, int64, error)
	Update(ctx context.Context, j *domain.Jurusan) error
	Delete(ctx context.Context, id string) error
}

type jurusanRepository struct {
	db *gorm.DB
}

func NewJurusanRepository(db *gorm.DB) JurusanRepository {
	return &jurusanRepository{db: db}
}

func (r *jurusanRepository) Create(ctx context.Context, j *domain.Jurusan) error {
	return r.db.WithContext(ctx).Create(j).Error
}

func (r *jurusanRepository) FindByID(ctx context.Context, id string) (*domain.Jurusan, error) {
	var j domain.Jurusan
	err := r.db.WithContext(ctx).
		Preload("Kelas").
		Preload("Mapels").
		First(&j, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &j, nil
}

func (r *jurusanRepository) FindByKode(ctx context.Context, kode string) (*domain.Jurusan, error) {
	var j domain.Jurusan
	err := r.db.WithContext(ctx).First(&j, "kode = ?", kode).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &j, nil
}

func (r *jurusanRepository) FindAll(ctx context.Context, filter JurusanFilter) ([]domain.Jurusan, int64, error) {
	var list []domain.Jurusan
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Jurusan{})

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("kode LIKE ? OR nama LIKE ?", searchTerm, searchTerm)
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
		Preload("Kelas").
		Order("nama ASC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *jurusanRepository) Update(ctx context.Context, j *domain.Jurusan) error {
	return r.db.WithContext(ctx).Save(j).Error
}

func (r *jurusanRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.Jurusan{}, "id = ?", id).Error
}
