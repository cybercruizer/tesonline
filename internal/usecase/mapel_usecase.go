package usecase

import (
	"context"
	"errors"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrMapelNotFound   = errors.New("mata pelajaran tidak ditemukan")
	ErrMapelKodeExists = errors.New("kode mata pelajaran sudah digunakan")
)

type CreateMapelRequest struct {
	Kode       string   `json:"kode" validate:"required,min=2,max=50"`
	Nama       string   `json:"nama" validate:"required,min=2,max=150"`
	Kelompok   string   `json:"kelompok,omitempty"`
	JurusanIDs []string `json:"jurusan_ids,omitempty"`
	GuruIDs    []string `json:"guru_ids,omitempty"`
}

type UpdateMapelRequest struct {
	Nama       string   `json:"nama,omitempty" validate:"omitempty,min=2,max=150"`
	Kelompok   string   `json:"kelompok,omitempty"`
	JurusanIDs []string `json:"jurusan_ids,omitempty"`
	GuruIDs    []string `json:"guru_ids,omitempty"`
}

type MapelUsecase interface {
	Create(ctx context.Context, req CreateMapelRequest) (*domain.Mapel, error)
	GetByID(ctx context.Context, id string) (*domain.Mapel, error)
	GetAll(ctx context.Context, filter repo.MapelFilter) ([]domain.Mapel, int64, error)
	Update(ctx context.Context, id string, req UpdateMapelRequest) (*domain.Mapel, error)
	Delete(ctx context.Context, id string) error
}

type mapelUsecase struct {
	mapelRepo repo.MapelRepository
}

func NewMapelUsecase(mapelRepo repo.MapelRepository) MapelUsecase {
	return &mapelUsecase{mapelRepo: mapelRepo}
}

func (u *mapelUsecase) Create(ctx context.Context, req CreateMapelRequest) (*domain.Mapel, error) {
	existing, err := u.mapelRepo.FindByKode(ctx, req.Kode)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, ErrMapelKodeExists
	}

	m := &domain.Mapel{
		Kode:     req.Kode,
		Nama:     req.Nama,
		Kelompok: req.Kelompok,
	}

	if err := u.mapelRepo.Create(ctx, m, req.JurusanIDs, req.GuruIDs); err != nil {
		return nil, err
	}

	// Refetch with preloads
	return u.mapelRepo.FindByID(ctx, m.ID)
}

func (u *mapelUsecase) GetByID(ctx context.Context, id string) (*domain.Mapel, error) {
	m, err := u.mapelRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, ErrMapelNotFound
	}
	return m, nil
}

func (u *mapelUsecase) GetAll(ctx context.Context, filter repo.MapelFilter) ([]domain.Mapel, int64, error) {
	return u.mapelRepo.FindAll(ctx, filter)
}

func (u *mapelUsecase) Update(ctx context.Context, id string, req UpdateMapelRequest) (*domain.Mapel, error) {
	m, err := u.mapelRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if m == nil {
		return nil, ErrMapelNotFound
	}

	if req.Nama != "" {
		m.Nama = req.Nama
	}
	if req.Kelompok != "" {
		m.Kelompok = req.Kelompok
	}

	if err := u.mapelRepo.Update(ctx, m, req.JurusanIDs, req.GuruIDs); err != nil {
		return nil, err
	}

	return u.mapelRepo.FindByID(ctx, m.ID)
}

func (u *mapelUsecase) Delete(ctx context.Context, id string) error {
	m, err := u.mapelRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if m == nil {
		return ErrMapelNotFound
	}
	return u.mapelRepo.Delete(ctx, id)
}
