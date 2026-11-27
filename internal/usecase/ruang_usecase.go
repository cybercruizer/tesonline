package usecase

import (
	"context"
	"errors"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrRuangNotFound   = errors.New("ruang ujian tidak ditemukan")
	ErrRuangNamaExists = errors.New("nama ruang ujian sudah digunakan")
)

type CreateRuangRequest struct {
	Nama      string `json:"nama" validate:"required,min=2,max=100"`
	Lokasi    string `json:"lokasi,omitempty"`
	Kapasitas int    `json:"kapasitas" validate:"omitempty,min=1,max=200"`
	IsActive  *bool  `json:"is_active,omitempty"`
}

type UpdateRuangRequest struct {
	Nama      string `json:"nama,omitempty" validate:"omitempty,min=2,max=100"`
	Lokasi    string `json:"lokasi,omitempty"`
	Kapasitas int    `json:"kapasitas,omitempty" validate:"omitempty,min=1,max=200"`
	IsActive  *bool  `json:"is_active,omitempty"`
}

type RuangUsecase interface {
	Create(ctx context.Context, req CreateRuangRequest) (*domain.RuangUjian, error)
	GetByID(ctx context.Context, id string) (*domain.RuangUjian, error)
	GetAll(ctx context.Context, filter repo.RuangFilter) ([]domain.RuangUjian, int64, error)
	Update(ctx context.Context, id string, req UpdateRuangRequest) (*domain.RuangUjian, error)
	Delete(ctx context.Context, id string) error
}

type ruangUsecase struct {
	ruangRepo repo.RuangRepository
}

func NewRuangUsecase(ruangRepo repo.RuangRepository) RuangUsecase {
	return &ruangUsecase{ruangRepo: ruangRepo}
}

func (u *ruangUsecase) Create(ctx context.Context, req CreateRuangRequest) (*domain.RuangUjian, error) {
	existing, err := u.ruangRepo.FindByName(ctx, req.Nama)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrRuangNamaExists
	}

	kapasitas := 40
	if req.Kapasitas > 0 {
		kapasitas = req.Kapasitas
	}

	isActive := true
	if req.IsActive != nil {
		isActive = *req.IsActive
	}

	r := &domain.RuangUjian{
		Nama:      req.Nama,
		Lokasi:    req.Lokasi,
		Kapasitas: kapasitas,
		IsActive:  isActive,
	}

	if err := u.ruangRepo.Create(ctx, r); err != nil {
		return nil, err
	}

	return r, nil
}

func (u *ruangUsecase) GetByID(ctx context.Context, id string) (*domain.RuangUjian, error) {
	r, err := u.ruangRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, ErrRuangNotFound
	}
	return r, nil
}

func (u *ruangUsecase) GetAll(ctx context.Context, filter repo.RuangFilter) ([]domain.RuangUjian, int64, error) {
	return u.ruangRepo.FindAll(ctx, filter)
}

func (u *ruangUsecase) Update(ctx context.Context, id string, req UpdateRuangRequest) (*domain.RuangUjian, error) {
	r, err := u.ruangRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if r == nil {
		return nil, ErrRuangNotFound
	}

	if req.Nama != "" && req.Nama != r.Nama {
		existing, err := u.ruangRepo.FindByName(ctx, req.Nama)
		if err != nil {
			return nil, err
		}
		if existing != nil {
			return nil, ErrRuangNamaExists
		}
		r.Nama = req.Nama
	}

	if req.Lokasi != "" {
		r.Lokasi = req.Lokasi
	}
	if req.Kapasitas > 0 {
		r.Kapasitas = req.Kapasitas
	}
	if req.IsActive != nil {
		r.IsActive = *req.IsActive
	}

	if err := u.ruangRepo.Update(ctx, r); err != nil {
		return nil, err
	}

	return r, nil
}

func (u *ruangUsecase) Delete(ctx context.Context, id string) error {
	r, err := u.ruangRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if r == nil {
		return ErrRuangNotFound
	}
	return u.ruangRepo.Delete(ctx, id)
}
