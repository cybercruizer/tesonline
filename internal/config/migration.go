package config

import (
	"fmt"
	"log/slog"

	"tesonline/internal/domain"
	"tesonline/internal/pkg/hash"

	"gorm.io/gorm"
)

// AutoMigrate runs GORM auto-migration for all domain entities.
func AutoMigrate(db *gorm.DB) error {
	slog.Info("Running database AutoMigrate for all domain models...")

	models := []interface{}{
		&domain.User{},
		&domain.GuruProfile{},
		&domain.SiswaProfile{},
		&domain.Jurusan{},
		&domain.Kelas{},
		&domain.Mapel{},
		&domain.RuangUjian{},
		&domain.BankSoal{},
		&domain.Soal{},
		&domain.OpsiJawaban{},
		&domain.EventUjian{},
		&domain.EventPeserta{},
		&domain.EventPengawas{},
		&domain.EventKelas{},
		&domain.PesertaSoal{},
		&domain.JawabanSiswa{},
		&domain.ViolationLog{},
	}

	for _, model := range models {
		if err := db.AutoMigrate(model); err != nil {
			return fmt.Errorf("failed to automigrate model %T: %w", model, err)
		}
	}

	slog.Info("Database AutoMigrate completed successfully")

	// Seed default admin if no users exist
	if err := SeedDefaultAdmin(db); err != nil {
		slog.Error("Failed to seed default admin", "error", err)
		return err
	}

	return nil
}

// SeedDefaultAdmin creates a default admin user if no admin user is present.
func SeedDefaultAdmin(db *gorm.DB) error {
	var count int64
	if err := db.Model(&domain.User{}).Where("role = ?", domain.RoleAdmin).Count(&count).Error; err != nil {
		return err
	}

	if count == 0 {
		hashedPass, err := hash.HashPassword("admin123")
		if err != nil {
			return fmt.Errorf("failed to hash default admin password: %w", err)
		}

		admin := domain.User{
			Username:     "admin",
			PasswordHash: hashedPass,
			NamaLengkap:  "Administrator",
			Role:         domain.RoleAdmin,
			IsActive:     true,
		}

		if err := db.Create(&admin).Error; err != nil {
			return fmt.Errorf("failed to create default admin: %w", err)
		}
		slog.Info("Default admin user created successfully", "username", "admin")
	}

	return nil
}
