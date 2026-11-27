package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type RuangFilter struct {
	Search   string
	IsActive *bool
	Page     int64
	Limit    int64
}

type RuangRepository interface {
	Create(ctx context.Context, r *domain.RuangUjian) error
	FindByID(ctx context.Context, id string) (*domain.RuangUjian, error)
	FindByName(ctx context.Context, nama string) (*domain.RuangUjian, error)
	FindAll(ctx context.Context, filter RuangFilter) ([]domain.RuangUjian, int64, error)
	Update(ctx context.Context, r *domain.RuangUjian) error
	Delete(ctx context.Context, id string) error
}

type ruangRepository struct {
	db *gorm.DB
}

func NewRuangRepository(db *gorm.DB) RuangRepository {
	return &ruangRepository{db: db}
}

func (repo *ruangRepository) Create(ctx context.Context, r *domain.RuangUjian) error {
	return repo.db.WithContext(ctx).Create(r).Error
}

func (repo *ruangRepository) FindByID(ctx context.Context, id string) (*domain.RuangUjian, error) {
	var r domain.RuangUjian
	err := repo.db.WithContext(ctx).First(&r, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func (repo *ruangRepository) FindByName(ctx context.Context, nama string) (*domain.RuangUjian, error) {
	var r domain.RuangUjian
	err := repo.db.WithContext(ctx).First(&r, "nama = ?", nama).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &r, nil
}

func (repo *ruangRepository) FindAll(ctx context.Context, filter RuangFilter) ([]domain.RuangUjian, int64, error) {
	var list []domain.RuangUjian
	var total int64

	query := repo.db.WithContext(ctx).Model(&domain.RuangUjian{})

	if filter.IsActive != nil {
		query = query.Where("is_active = ?", *filter.IsActive)
	}

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("nama LIKE ? OR lokasi LIKE ?", searchTerm, searchTerm)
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
		Order("nama ASC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (repo *ruangRepository) Update(ctx context.Context, r *domain.RuangUjian) error {
	return repo.db.WithContext(ctx).Save(r).Error
}

func (repo *ruangRepository) Delete(ctx context.Context, id string) error {
	return repo.db.WithContext(ctx).Delete(&domain.RuangUjian{}, "id = ?", id).Error
}
