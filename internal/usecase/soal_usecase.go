package usecase

import (
	"context"
	"errors"
	"fmt"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

var (
	ErrSoalNotFound        = errors.New("soal tidak ditemukan")
	ErrInvalidTipeSoal     = errors.New("tipe soal tidak valid (pg, pg_kompleks, isian, essay, benar_salah)")
	ErrInvalidKesulitan    = errors.New("tingkat kesulitan tidak valid (mudah, sedang, sulit)")
	ErrOpsiPGHarusSatu     = errors.New("soal pilihan ganda harus memiliki minimal 2 opsi dan tepat 1 jawaban benar")
	ErrOpsiPGKompleksMin1  = errors.New("soal pilihan ganda kompleks harus memiliki minimal 2 opsi dan minimal 1 jawaban benar")
	ErrOpsiBenarSalah      = errors.New("soal benar/salah harus memiliki tepat 2 opsi (Benar dan Salah) dengan 1 jawaban benar")
)

type OpsiItemRequest struct {
	Konten    string `json:"konten" validate:"required"`
	IsCorrect bool   `json:"is_correct"`
	Urutan    int    `json:"urutan,omitempty"`
}

type CreateSoalRequest struct {
	BankSoalID       string                  `json:"bank_soal_id" validate:"required"`
	Tipe             domain.TipeSoal         `json:"tipe" validate:"required"`
	Konten           string                  `json:"konten" validate:"required"`
	TingkatKesulitan domain.TingkatKesulitan `json:"tingkat_kesulitan" validate:"omitempty"`
	BobotPoin        int                     `json:"bobot_poin" validate:"omitempty,min=1"`
	Tags             string                  `json:"tags,omitempty"`
	MediaURL         string                  `json:"media_url,omitempty"`
	Opsi             []OpsiItemRequest       `json:"opsi,omitempty"`
}

type UpdateSoalRequest struct {
	Tipe             domain.TipeSoal         `json:"tipe,omitempty"`
	Konten           string                  `json:"konten,omitempty"`
	TingkatKesulitan domain.TingkatKesulitan `json:"tingkat_kesulitan,omitempty"`
	BobotPoin        int                     `json:"bobot_poin,omitempty" validate:"omitempty,min=1"`
	Tags             string                  `json:"tags,omitempty"`
	MediaURL         string                  `json:"media_url,omitempty"`
	Opsi             []OpsiItemRequest       `json:"opsi,omitempty"`
}

type SoalUsecase interface {
	Create(ctx context.Context, req CreateSoalRequest) (*domain.Soal, error)
	GetByID(ctx context.Context, id string) (*domain.Soal, error)
	GetAll(ctx context.Context, filter repo.SoalFilter) ([]domain.Soal, int64, error)
	Update(ctx context.Context, id string, req UpdateSoalRequest) (*domain.Soal, error)
	Delete(ctx context.Context, id string) error
}

type soalUsecase struct {
	soalRepo     repo.SoalRepository
	bankSoalRepo repo.BankSoalRepository
}

func NewSoalUsecase(
	soalRepo repo.SoalRepository,
	bankSoalRepo repo.BankSoalRepository,
) SoalUsecase {
	return &soalUsecase{
		soalRepo:     soalRepo,
		bankSoalRepo: bankSoalRepo,
	}
}

func validateSoalOptions(tipe domain.TipeSoal, opsi []OpsiItemRequest) error {
	switch tipe {
	case domain.TipeSoalPG:
		if len(opsi) < 2 {
			return ErrOpsiPGHarusSatu
		}
		correctCount := 0
		for _, o := range opsi {
			if o.IsCorrect {
				correctCount++
			}
		}
		if correctCount != 1 {
			return ErrOpsiPGHarusSatu
		}

	case domain.TipeSoalPGKompleks:
		if len(opsi) < 2 {
			return ErrOpsiPGKompleksMin1
		}
		correctCount := 0
		for _, o := range opsi {
			if o.IsCorrect {
				correctCount++
			}
		}
		if correctCount < 1 {
			return ErrOpsiPGKompleksMin1
		}

	case domain.TipeSoalBenarSalah:
		if len(opsi) != 2 {
			return ErrOpsiBenarSalah
		}
		correctCount := 0
		for _, o := range opsi {
			if o.IsCorrect {
				correctCount++
			}
		}
		if correctCount != 1 {
			return ErrOpsiBenarSalah
		}
	}

	return nil
}

func (u *soalUsecase) Create(ctx context.Context, req CreateSoalRequest) (*domain.Soal, error) {
	bs, err := u.bankSoalRepo.FindByID(ctx, req.BankSoalID)
	if err != nil {
		return nil, err
	}
	if bs == nil {
		return nil, ErrBankSoalNotFound
	}

	if req.Tipe != domain.TipeSoalPG &&
		req.Tipe != domain.TipeSoalPGKompleks &&
		req.Tipe != domain.TipeSoalIsian &&
		req.Tipe != domain.TipeSoalEssay &&
		req.Tipe != domain.TipeSoalBenarSalah {
		return nil, ErrInvalidTipeSoal
	}

	kesulitan := domain.KesulitanSedang
	if req.TingkatKesulitan != "" {
		if req.TingkatKesulitan != domain.KesulitanMudah &&
			req.TingkatKesulitan != domain.KesulitanSedang &&
			req.TingkatKesulitan != domain.KesulitanSulit {
			return nil, ErrInvalidKesulitan
		}
		kesulitan = req.TingkatKesulitan
	}

	if err := validateSoalOptions(req.Tipe, req.Opsi); err != nil {
		return nil, err
	}

	bobot := 10
	if req.BobotPoin > 0 {
		bobot = req.BobotPoin
	}

	s := &domain.Soal{
		BankSoalID:       req.BankSoalID,
		Tipe:             req.Tipe,
		Konten:           req.Konten,
		TingkatKesulitan: kesulitan,
		BobotPoin:        bobot,
		Tags:             req.Tags,
		MediaURL:         req.MediaURL,
	}

	var opsiEntities []domain.OpsiJawaban
	for i, o := range req.Opsi {
		urutan := o.Urutan
		if urutan == 0 {
			urutan = i + 1
		}
		opsiEntities = append(opsiEntities, domain.OpsiJawaban{
			Konten:    o.Konten,
			IsCorrect: o.IsCorrect,
			Urutan:    urutan,
		})
	}

	if err := u.soalRepo.Create(ctx, s, opsiEntities); err != nil {
		return nil, fmt.Errorf("gagal membuat soal: %w", err)
	}

	return u.soalRepo.FindByID(ctx, s.ID)
}

func (u *soalUsecase) GetByID(ctx context.Context, id string) (*domain.Soal, error) {
	s, err := u.soalRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, ErrSoalNotFound
	}
	return s, nil
}

func (u *soalUsecase) GetAll(ctx context.Context, filter repo.SoalFilter) ([]domain.Soal, int64, error) {
	return u.soalRepo.FindAll(ctx, filter)
}

func (u *soalUsecase) Update(ctx context.Context, id string, req UpdateSoalRequest) (*domain.Soal, error) {
	s, err := u.soalRepo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	if s == nil {
		return nil, ErrSoalNotFound
	}

	tipe := s.Tipe
	if req.Tipe != "" {
		if req.Tipe != domain.TipeSoalPG &&
			req.Tipe != domain.TipeSoalPGKompleks &&
			req.Tipe != domain.TipeSoalIsian &&
			req.Tipe != domain.TipeSoalEssay &&
			req.Tipe != domain.TipeSoalBenarSalah {
			return nil, ErrInvalidTipeSoal
		}
		s.Tipe = req.Tipe
		tipe = req.Tipe
	}

	if req.Konten != "" {
		s.Konten = req.Konten
	}
	if req.TingkatKesulitan != "" {
		if req.TingkatKesulitan != domain.KesulitanMudah &&
			req.TingkatKesulitan != domain.KesulitanSedang &&
			req.TingkatKesulitan != domain.KesulitanSulit {
			return nil, ErrInvalidKesulitan
		}
		s.TingkatKesulitan = req.TingkatKesulitan
	}
	if req.BobotPoin > 0 {
		s.BobotPoin = req.BobotPoin
	}
	if req.Tags != "" {
		s.Tags = req.Tags
	}
	if req.MediaURL != "" {
		s.MediaURL = req.MediaURL
	}

	var opsiEntities []domain.OpsiJawaban
	if req.Opsi != nil {
		if err := validateSoalOptions(tipe, req.Opsi); err != nil {
			return nil, err
		}
		for i, o := range req.Opsi {
			urutan := o.Urutan
			if urutan == 0 {
				urutan = i + 1
			}
			opsiEntities = append(opsiEntities, domain.OpsiJawaban{
				Konten:    o.Konten,
				IsCorrect: o.IsCorrect,
				Urutan:    urutan,
			})
		}
	}

	if err := u.soalRepo.Update(ctx, s, opsiEntities); err != nil {
		return nil, err
	}

	return u.soalRepo.FindByID(ctx, s.ID)
}

func (u *soalUsecase) Delete(ctx context.Context, id string) error {
	s, err := u.soalRepo.FindByID(ctx, id)
	if err != nil {
		return err
	}
	if s == nil {
		return ErrSoalNotFound
	}
	return u.soalRepo.Delete(ctx, id)
}
