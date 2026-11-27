package gorm

import (
	"context"
	"errors"

	"tesonline/internal/domain"

	"gorm.io/gorm"
)

type SoalFilter struct {
	BankSoalID       string
	Tipe             domain.TipeSoal
	TingkatKesulitan domain.TingkatKesulitan
	Tags             string
	Search           string
	Page             int64
	Limit            int64
}

type SoalRepository interface {
	Create(ctx context.Context, s *domain.Soal, opsi []domain.OpsiJawaban) error
	FindByID(ctx context.Context, id string) (*domain.Soal, error)
	FindAll(ctx context.Context, filter SoalFilter) ([]domain.Soal, int64, error)
	Update(ctx context.Context, s *domain.Soal, opsi []domain.OpsiJawaban) error
	Delete(ctx context.Context, id string) error
	CreateBatch(ctx context.Context, items []struct {
		Soal domain.Soal
		Opsi []domain.OpsiJawaban
	}) error
}

type soalRepository struct {
	db *gorm.DB
}

func NewSoalRepository(db *gorm.DB) SoalRepository {
	return &soalRepository{db: db}
}

func (r *soalRepository) Create(ctx context.Context, s *domain.Soal, opsi []domain.OpsiJawaban) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(s).Error; err != nil {
			return err
		}

		if len(opsi) > 0 {
			for i := range opsi {
				opsi[i].SoalID = s.ID
				if opsi[i].Urutan == 0 {
					opsi[i].Urutan = i + 1
				}
				if err := tx.Create(&opsi[i]).Error; err != nil {
					return err
				}
			}
			s.Opsi = opsi
		}

		return nil
	})
}

func (r *soalRepository) FindByID(ctx context.Context, id string) (*domain.Soal, error) {
	var s domain.Soal
	err := r.db.WithContext(ctx).
		Preload("Opsi", func(db *gorm.DB) *gorm.DB {
			return db.Order("urutan ASC, id ASC")
		}).
		First(&s, "id = ?", id).Error
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, nil
		}
		return nil, err
	}
	return &s, nil
}

func (r *soalRepository) FindAll(ctx context.Context, filter SoalFilter) ([]domain.Soal, int64, error) {
	var list []domain.Soal
	var total int64

	query := r.db.WithContext(ctx).Model(&domain.Soal{})

	if filter.BankSoalID != "" {
		query = query.Where("bank_soal_id = ?", filter.BankSoalID)
	}

	if filter.Tipe != "" {
		query = query.Where("tipe = ?", filter.Tipe)
	}

	if filter.TingkatKesulitan != "" {
		query = query.Where("tingkat_kesulitan = ?", filter.TingkatKesulitan)
	}

	if filter.Tags != "" {
		searchTerm := "%" + filter.Tags + "%"
		query = query.Where("tags LIKE ?", searchTerm)
	}

	if filter.Search != "" {
		searchTerm := "%" + filter.Search + "%"
		query = query.Where("konten LIKE ? OR tags LIKE ?", searchTerm, searchTerm)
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
		Preload("Opsi", func(db *gorm.DB) *gorm.DB {
			return db.Order("urutan ASC, id ASC")
		}).
		Order("created_at ASC").
		Offset(int(offset)).
		Limit(int(filter.Limit)).
		Find(&list).Error
	if err != nil {
		return nil, 0, err
	}

	return list, total, nil
}

func (r *soalRepository) Update(ctx context.Context, s *domain.Soal, opsi []domain.OpsiJawaban) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Save(s).Error; err != nil {
			return err
		}

		if opsi != nil {
			// Replace existing options
			if err := tx.Where("soal_id = ?", s.ID).Delete(&domain.OpsiJawaban{}).Error; err != nil {
				return err
			}

			for i := range opsi {
				opsi[i].ID = "" // generate fresh ID
				opsi[i].SoalID = s.ID
				if opsi[i].Urutan == 0 {
					opsi[i].Urutan = i + 1
				}
				if err := tx.Create(&opsi[i]).Error; err != nil {
					return err
				}
			}
			s.Opsi = opsi
		}

		return nil
	})
}

func (r *soalRepository) Delete(ctx context.Context, id string) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("soal_id = ?", id).Delete(&domain.OpsiJawaban{}).Error; err != nil {
			return err
		}
		return tx.Delete(&domain.Soal{}, "id = ?", id).Error
	})
}

func (r *soalRepository) CreateBatch(ctx context.Context, items []struct {
	Soal domain.Soal
	Opsi []domain.OpsiJawaban
}) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range items {
			item := &items[i]
			if err := tx.Create(&item.Soal).Error; err != nil {
				return err
			}
			for j := range item.Opsi {
				item.Opsi[j].SoalID = item.Soal.ID
				if item.Opsi[j].Urutan == 0 {
					item.Opsi[j].Urutan = j + 1
				}
				if err := tx.Create(&item.Opsi[j]).Error; err != nil {
					return err
				}
			}
		}
		return nil
	})
}
