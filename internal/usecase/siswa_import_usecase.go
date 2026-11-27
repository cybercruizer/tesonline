package usecase

import (
	"context"
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"strings"

	"tesonline/internal/domain"
	"tesonline/internal/pkg/hash"
	repo "tesonline/internal/repository/gorm"
)

type ImportRowError struct {
	Row      int    `json:"row"`
	Username string `json:"username"`
	NIS      string `json:"nis"`
	Reason   string `json:"reason"`
}

type ImportSiswaResult struct {
	TotalRows    int              `json:"total_rows"`
	SuccessCount int              `json:"success_count"`
	FailedCount  int              `json:"failed_count"`
	Errors       []ImportRowError `json:"errors,omitempty"`
}

type SiswaImportUsecase interface {
	ImportCSV(ctx context.Context, reader io.Reader) (*ImportSiswaResult, error)
}

type siswaImportUsecase struct {
	userRepo    repo.UserRepository
	kelasRepo   repo.KelasRepository
	jurusanRepo repo.JurusanRepository
}

func NewSiswaImportUsecase(
	userRepo repo.UserRepository,
	kelasRepo repo.KelasRepository,
	jurusanRepo repo.JurusanRepository,
) SiswaImportUsecase {
	return &siswaImportUsecase{
		userRepo:    userRepo,
		kelasRepo:   kelasRepo,
		jurusanRepo: jurusanRepo,
	}
}

func (u *siswaImportUsecase) ImportCSV(ctx context.Context, reader io.Reader) (*ImportSiswaResult, error) {
	csvReader := csv.NewReader(reader)
	csvReader.TrimLeadingSpace = true
	csvReader.FieldsPerRecord = -1

	headers, err := csvReader.Read()
	if err != nil {
		return nil, fmt.Errorf("gagal membaca header CSV: %w", err)
	}

	headerMap := make(map[string]int)
	for idx, h := range headers {
		clean := strings.ToLower(strings.TrimSpace(h))
		headerMap[clean] = idx
	}

	reqHeaders := []string{"username", "password", "nama_lengkap", "nis"}
	for _, reqH := range reqHeaders {
		if _, ok := headerMap[reqH]; !ok {
			return nil, fmt.Errorf("kolom wajib '%s' tidak ditemukan dalam header CSV", reqH)
		}
	}

	result := &ImportSiswaResult{}
	rowNum := 1

	for {
		record, err := csvReader.Read()
		if err == io.EOF {
			break
		}
		if err != nil {
			return nil, fmt.Errorf("error membaca baris %d: %w", rowNum+1, err)
		}

		rowNum++
		result.TotalRows++

		username := strings.TrimSpace(record[headerMap["username"]])
		password := strings.TrimSpace(record[headerMap["password"]])
		namaLengkap := strings.TrimSpace(record[headerMap["nama_lengkap"]])
		nis := strings.TrimSpace(record[headerMap["nis"]])

		var kelasIdentifier string
		if idx, ok := headerMap["kelas"]; ok && idx < len(record) {
			kelasIdentifier = strings.TrimSpace(record[idx])
		}
		var jurusanIdentifier string
		if idx, ok := headerMap["jurusan"]; ok && idx < len(record) {
			jurusanIdentifier = strings.TrimSpace(record[idx])
		}

		// Validation
		if username == "" || password == "" || namaLengkap == "" || nis == "" {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   "username, password, nama_lengkap, dan nis tidak boleh kosong",
			})
			continue
		}

		if len(password) < 6 {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   "password minimal 6 karakter",
			})
			continue
		}

		// Check duplicate username
		existingUser, err := u.userRepo.FindByUsername(ctx, username)
		if err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   fmt.Sprintf("gagal memeriksa username: %v", err),
			})
			continue
		}
		if existingUser != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   "username sudah digunakan",
			})
			continue
		}

		// Check duplicate NIS
		existingNIS, err := u.userRepo.FindSiswaByNIS(ctx, nis)
		if err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   fmt.Sprintf("gagal memeriksa nis: %v", err),
			})
			continue
		}
		if existingNIS != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   "NIS sudah digunakan",
			})
			continue
		}

		// Match Kelas if provided
		var kelasID string
		if kelasIdentifier != "" {
			k, _ := u.kelasRepo.FindByName(ctx, kelasIdentifier)
			if k != nil {
				kelasID = k.ID
			} else {
				kByID, _ := u.kelasRepo.FindByID(ctx, kelasIdentifier)
				if kByID != nil {
					kelasID = kByID.ID
				}
			}
		}

		// Match Jurusan if provided
		var jurusanID string
		if jurusanIdentifier != "" {
			j, _ := u.jurusanRepo.FindByKode(ctx, jurusanIdentifier)
			if j != nil {
				jurusanID = j.ID
			} else {
				jByID, _ := u.jurusanRepo.FindByID(ctx, jurusanIdentifier)
				if jByID != nil {
					jurusanID = jByID.ID
				}
			}
		}

		// Hash password
		hashedPassword, err := hash.HashPassword(password)
		if err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   fmt.Sprintf("gagal hash password: %v", err),
			})
			continue
		}

		// Create user
		user := &domain.User{
			Username:     username,
			PasswordHash: hashedPassword,
			NamaLengkap:  namaLengkap,
			Role:         domain.RoleSiswa,
			IsActive:     true,
		}

		if err := u.userRepo.Create(ctx, user); err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   fmt.Sprintf("gagal menyimpan user: %v", err),
			})
			continue
		}

		var kID *string
		if kelasID != "" {
			kID = &kelasID
		}
		var jID *string
		if jurusanID != "" {
			jID = &jurusanID
		}

		siswaProfile := &domain.SiswaProfile{
			UserID:    user.ID,
			NIS:       nis,
			KelasID:   kID,
			JurusanID: jID,
		}

		if err := u.userRepo.CreateSiswaProfile(ctx, siswaProfile); err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:      rowNum,
				Username: username,
				NIS:      nis,
				Reason:   fmt.Sprintf("gagal menyimpan profil siswa: %v", err),
			})
			continue
		}

		result.SuccessCount++
	}

	if result.TotalRows == 0 {
		return nil, errors.New("file CSV kosong atau tidak memiliki data")
	}

	return result, nil
}
