package usecase

import (
	"context"
	"errors"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrKelasNotFound = errors.New("kelas tidak ditemukan")
)

type CreateKelasRequest struct {
	Nama      string `json:"nama" validate:"required,min=2,max=100"`
	Tingkat   int    `json:"tingkat" validate:"required,min=1,max=13"`
	JurusanID string `json:"jurusan_id" validate:"required"`
	Kapasitas int    `json:"kapasitas" validate:"omitempty,min=1,max=100"`
}

type UpdateKelasRequest struct {
	Nama      string `json:"nama,omitempty" validate:"omitempty,min=2,max=100"`
	Tingkat   int    `json:"tingkat,omitempty" validate:"omitempty,min=1,max=13"`
	JurusanID string `json:"jurusan_id,omitempty"`
	Kapasitas int    `json:"kapasitas,omitempty" validate:"omitempty,min=1,max=100"`
}

type KelasUsecase interface {
	Create(ctx context.Context, req CreateKelasRequest) (*domain.Kelas, error)
	GetByID(ctx context.Context, id string) (*domain.Kelas, error)
	GetAll(ctx context.Context, filter repo.KelasFilter) ([]domain.Kelas, int64, error)
	Update(ctx context.Context, id string, req UpdateKelasRequest) (*domain.Kelas, error)
	Delete(ctx context.Context, id string) error
}

type kelasUsecase struct {
	kelasRepo   repo.KelasRepository
	jurusanRepo repo.JurusanRepository
}

func NewKelasUsecase(kelasRepo repo.KelasRepository, jurusanRepo repo.JurusanRepository) KelasUsecase {
	return &kelasUsecase{
		kelasRepo:   kelasRepo,
		jurusanRepo: jurusanRepo,
	}
}

func (u *kelasUsecase) Create(ctx context.Context, req CreateKelasRequest) (*domain.Kelas, error) {
	jurusan, err := u.jurusanRepo.FindByID(ctx, req.JurusanID)
	if err != nil {
		return nil, err
	}
	if jurusan == nil {
		return nil, ErrJurusanNotFound
	}

	kapasitas := 36
	if req.Kapasitas > 0 {
		kapasitas = req.Kapasitas
	}

	k := &domain.Kelas{
		Nama:      req.Nama,
		Tingkat:   req.Tingkat,
		JurusanID: req.JurusanID,
		Kapasitas: kapasitas,
	}

	if err := u.kelasRepo.Create(ctx, k); err != nil {
		return nil, err
	}

	k.Jurusan = jurusan
	return k, nil
}

func (u *kelasUsecase) GetByID(ctx context.Context, id string) (*domain.Kelas, error) {
	k, err := u.kelasRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if k == nil {
		return nil, ErrKelasNotFound
	}
	return k, nil
}

func (u *kelasUsecase) GetAll(ctx context.Context, filter repo.KelasFilter) ([]domain.Kelas, int64, error) {
	return u.kelasRepo.FindAll(ctx, filter)
}

func (u *kelasUsecase) Update(ctx context.Context, id string, req UpdateKelasRequest) (*domain.Kelas, error) {
	k, err := u.kelasRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if k == nil {
		return nil, ErrKelasNotFound
	}

	if req.JurusanID != "" {
		jurusan, err := u.jurusanRepo.FindByID(ctx, req.JurusanID)
		if err != nil {
			return nil, err
		}
		if jurusan == nil {
			return nil, ErrJurusanNotFound
		}
		k.JurusanID = req.JurusanID
		k.Jurusan = jurusan
	}

	if req.Nama != "" {
		k.Nama = req.Nama
	}
	if req.Tingkat > 0 {
		k.Tingkat = req.Tingkat
	}
	if req.Kapasitas > 0 {
		k.Kapasitas = req.Kapasitas
	}

	if err := u.kelasRepo.Update(ctx, k); err != nil {
		return nil, err
	}

	return k, nil
}

func (u *kelasUsecase) Delete(ctx context.Context, id string) error {
	k, err := u.kelasRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if k == nil {
		return ErrKelasNotFound
	}
	return u.kelasRepo.Delete(ctx, id)
}
