package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type UserFilter struct {
	Role   domain.Role
	Search string
	Page   int64
	Limit  int64
}

type UserRepository interface {
	Create(ctx context.Context, user *domain.User) error
	FindByID(ctx context.Context, id string) (*domain.User, error)
	FindByUsername(ctx context.Context, username string) (*domain.User, error)
	FindAll(ctx context.Context, filter UserFilter) ([]domain.User, int64, error)
	Update(ctx context.Context, user *domain.User) error
	Delete(ctx context.Context, id string) error

	CreateGuruProfile(ctx context.Context, profile *domain.GuruProfile) error
	CreateSiswaProfile(ctx context.Context, profile *domain.SiswaProfile) error
	UpdateGuruProfile(ctx context.Context, profile *domain.GuruProfile) error
	UpdateSiswaProfile(ctx context.Context, profile *domain.SiswaProfile) error
	FindSiswaByNIS(ctx context.Context, nis string) (*domain.SiswaProfile, error)
}

type userRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user *domain.User) error {
	return r.db.WithContext(ctx).Create(user).Error
}

func (r *userRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).
		Preload("GuruProfile").
		Preload("SiswaProfile.Kelas").
		Preload("SiswaProfile.Jurusan").
		First(&user, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindByUsername(ctx context.Context, username string) (*domain.User, error) {
	var user domain.User
	err := r.db.WithContext(ctx).
		Preload("GuruProfile").
		Preload("SiswaProfile.Kelas").
		Preload("SiswaProfile.Jurusan").
		First(&user, "username = ?", username).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &user, nil
}

func (r *userRepository) FindAll(ctx context.Context, filter UserFilter) ([]domain.User, int64, error) {
	var users []domain.User
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.User{})

	if filter.Role != "" {
		query = query.Where("role = ?", filter.Role)
	}

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("username LIKE ? OR nama_lengkap LIKE ?", searchTerm, searchTerm)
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
		Preload("GuruProfile").
		Preload("SiswaProfile.Kelas").
		Preload("SiswaProfile.Jurusan").
		Order("created_at DESC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&users).Error
	if err != nil {
		return nil, 0, err
	}

	return users, total, nil
}

func (r *userRepository) Update(ctx context.Context, user *domain.User) error {
	return r.db.WithContext(ctx).Save(user).Error
}

func (r *userRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Delete(&domain.User{}, "id = ?", id).Error
}

func (r *userRepository) CreateGuruProfile(ctx context.Context, profile *domain.GuruProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *userRepository) CreateSiswaProfile(ctx context.Context, profile *domain.SiswaProfile) error {
	return r.db.WithContext(ctx).Create(profile).Error
}

func (r *userRepository) UpdateGuruProfile(ctx context.Context, profile *domain.GuruProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

func (r *userRepository) UpdateSiswaProfile(ctx context.Context, profile *domain.SiswaProfile) error {
	return r.db.WithContext(ctx).Save(profile).Error
}

func (r *userRepository) FindSiswaByNIS(ctx context.Context, nis string) (*domain.SiswaProfile, error) {
	var profile domain.SiswaProfile
	err := r.db.WithContext(ctx).First(&profile, "nis = ?", nis).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &profile, nil
}
