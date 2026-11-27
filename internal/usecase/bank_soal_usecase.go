package usecase

import (
	"context"
	"errors"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrBankSoalNotFound = errors.New("bank soal tidak ditemukan")
)

type CreateBankSoalRequest struct {
	MapelID   string `json:"mapel_id" validate:"required"`
	Nama      string `json:"nama" validate:"required,min=2,max=150"`
	Deskripsi string `json:"deskripsi,omitempty"`
}

type UpdateBankSoalRequest struct {
	MapelID   string `json:"mapel_id,omitempty"`
	Nama      string `json:"nama,omitempty" validate:"omitempty,min=2,max=150"`
	Deskripsi string `json:"deskripsi,omitempty"`
}

type BankSoalResponse struct {
	domain.BankSoal
	TotalSoal int64 `json:"total_soal"`
}

type BankSoalUsecase interface {
	Create(ctx context.Context, creatorID string, req CreateBankSoalRequest) (*domain.BankSoal, error)
	GetByID(ctx context.Context, id string) (*BankSoalResponse, error)
	GetAll(ctx context.Context, filter repo.BankSoalFilter) ([]BankSoalResponse, int64, error)
	Update(ctx context.Context, id string, req UpdateBankSoalRequest) (*domain.BankSoal, error)
	Delete(ctx context.Context, id string) error
}

type bankSoalUsecase struct {
	bankSoalRepo repo.BankSoalRepository
	mapelRepo    repo.MapelRepository
}

func NewBankSoalUsecase(
	bankSoalRepo repo.BankSoalRepository,
	mapelRepo repo.MapelRepository,
) BankSoalUsecase {
	return &bankSoalUsecase{
		bankSoalRepo: bankSoalRepo,
		mapelRepo:    mapelRepo,
	}
}

func (u *bankSoalUsecase) Create(ctx context.Context, creatorID string, req CreateBankSoalRequest) (*domain.BankSoal, error) {
	mapel, err := u.mapelRepo.FindByID(ctx, req.MapelID)
	if err != nil {
		return nil, err
	}
	if mapel == nil {
		return nil, ErrMapelNotFound
	}

	bs := &domain.BankSoal{
		MapelID:   req.MapelID,
		Nama:      req.Nama,
		Deskripsi: req.Deskripsi,
		CreatedBy: creatorID,
	}

	if err := u.bankSoalRepo.Create(ctx, bs); err != nil {
		return nil, err
	}

	bs.Mapel = mapel
	return bs, nil
}

func (u *bankSoalUsecase) GetByID(ctx context.Context, id string) (*BankSoalResponse, error) {
	bs, err := u.bankSoalRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if bs == nil {
		return nil, ErrBankSoalNotFound
	}

	count, _ := u.bankSoalRepo.CountSoal(ctx, id)

	return &BankSoalResponse{
		BankSoal:  *bs,
		TotalSoal: count,
	}, nil
}

func (u *bankSoalUsecase) GetAll(ctx context.Context, filter repo.BankSoalFilter) ([]BankSoalResponse, int64, error) {
	list, total, err := u.bankSoalRepo.FindAll(ctx, filter)
	if err != nil {
		return nil, 0, err
	}

	var res []BankSoalResponse
	for _, bs := range list {
		count, _ := u.bankSoalRepo.CountSoal(ctx, bs.ID)
		res = append(res, BankSoalResponse{
			BankSoal:  bs,
			TotalSoal: count,
		})
	}

	return res, total, nil
}

func (u *bankSoalUsecase) Update(ctx context.Context, id string, req UpdateBankSoalRequest) (*domain.BankSoal, error) {
	bs, err := u.bankSoalRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if bs == nil {
		return nil, ErrBankSoalNotFound
	}

	if req.MapelID != "" && req.MapelID != bs.MapelID {
		mapel, err := u.mapelRepo.FindByID(ctx, req.MapelID)
		if err != nil {
			return nil, err
		}
		if mapel == nil {
			return nil, ErrMapelNotFound
		}
		bs.MapelID = req.MapelID
		bs.Mapel = mapel
	}

	if req.Nama != "" {
		bs.Nama = req.Nama
	}
	if req.Deskripsi != "" {
		bs.Deskripsi = req.Deskripsi
	}

	if err := u.bankSoalRepo.Update(ctx, bs); err != nil {
		return nil, err
	}

	return bs, nil
}

func (u *bankSoalUsecase) Delete(ctx context.Context, id string) error {
	bs, err := u.bankSoalRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if bs == nil {
		return ErrBankSoalNotFound
	}
	return u.bankSoalRepo.Delete(ctx, id)
}
