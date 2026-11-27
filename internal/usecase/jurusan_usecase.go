package usecase

import (
	"context"
	"errors"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrJurusanNotFound   = errors.New("jurusan tidak ditemukan")
	ErrJurusanKodeExists = errors.New("kode jurusan sudah digunakan")
)

type CreateJurusanRequest struct {
	Kode      string `json:"kode" validate:"required,min=2,max=50"`
	Nama      string `json:"nama" validate:"required,min=2,max=150"`
	Deskripsi string `json:"deskripsi,omitempty"`
}

type UpdateJurusanRequest struct {
	Nama      string `json:"nama,omitempty" validate:"omitempty,min=2,max=150"`
	Deskripsi string `json:"deskripsi,omitempty"`
}

type JurusanUsecase interface {
	Create(ctx context.Context, req CreateJurusanRequest) (*domain.Jurusan, error)
	GetByID(ctx context.Context, id string) (*domain.Jurusan, error)
	GetAll(ctx context.Context, filter repo.JurusanFilter) ([]domain.Jurusan, int64, error)
	Update(ctx context.Context, id string, req UpdateJurusanRequest) (*domain.Jurusan, error)
	Delete(ctx context.Context, id string) error
}

type jurusanUsecase struct {
	jurusanRepo repo.JurusanRepository
}

func NewJurusanUsecase(jurusanRepo repo.JurusanRepository) JurusanUsecase {
	return &jurusanUsecase{jurusanRepo: jurusanRepo}
}

func (u *jurusanUsecase) Create(ctx context.Context, req CreateJurusanRequest) (*domain.Jurusan, error) {
	existing, err := u.jurusanRepo.FindByKode(ctx, req.Kode)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrJurusanKodeExists
	}

	j := &domain.Jurusan{
		Kode:      req.Kode,
		Nama:      req.Nama,
		Deskripsi: req.Deskripsi,
	}

	if err := u.jurusanRepo.Create(ctx, j); err != nil {
		return nil, err
	}

	return j, nil
}

func (u *jurusanUsecase) GetByID(ctx context.Context, id string) (*domain.Jurusan, error) {
	j, err := u.jurusanRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if j == nil {
		return nil, ErrJurusanNotFound
	}
	return j, nil
}

func (u *jurusanUsecase) GetAll(ctx context.Context, filter repo.JurusanFilter) ([]domain.Jurusan, int64, error) {
	return u.jurusanRepo.FindAll(ctx, filter)
}

func (u *jurusanUsecase) Update(ctx context.Context, id string, req UpdateJurusanRequest) (*domain.Jurusan, error) {
	j, err := u.jurusanRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if j == nil {
		return nil, ErrJurusanNotFound
	}

	if req.Nama != "" {
		j.Nama = req.Nama
	}
	if req.Deskripsi != "" {
		j.Deskripsi = req.Deskripsi
	}

	if err := u.jurusanRepo.Update(ctx, j); err != nil {
		return nil, err
	}

	return j, nil
}

func (u *jurusanUsecase) Delete(ctx context.Context, id string) error {
	j, err := u.jurusanRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if j == nil {
		return ErrJurusanNotFound
	}
	return u.jurusanRepo.Delete(ctx, id)
}
