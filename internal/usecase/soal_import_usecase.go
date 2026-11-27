package usecase

import (
	"context"
	"encoding/csv"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"strconv"
	"strings"

	"tesonline/internal/domain"
	repo "tesonline/internal/repository/gorm"
)

type ImportSoalResult struct {
	TotalRows    int              `json:"total_rows"`
	SuccessCount int              `json:"success_count"`
	FailedCount  int              `json:"failed_count"`
	Errors       []ImportRowError `json:"errors,omitempty"`
}

type SoalImportUsecase interface {
	ImportCSV(ctx context.Context, bankSoalID string, reader io.Reader) (*ImportSoalResult, error)
	ImportJSON(ctx context.Context, bankSoalID string, reader io.Reader) (*ImportSoalResult, error)
}

type soalImportUsecase struct {
	soalUsecase  SoalUsecase
	bankSoalRepo repo.BankSoalRepository
}

func NewSoalImportUsecase(
	soalUsecase SoalUsecase,
	bankSoalRepo repo.BankSoalRepository,
) SoalImportUsecase {
	return &soalImportUsecase{
		soalUsecase:  soalUsecase,
		bankSoalRepo: bankSoalRepo,
	}
}

func (u *soalImportUsecase) ImportJSON(ctx context.Context, bankSoalID string, reader io.Reader) (*ImportSoalResult, error) {
	bs, err := u.bankSoalRepo.FindByID(ctx, bankSoalID)
	if err != nil {
		return nil, err
	}
	if bs == nil {
		return nil, ErrBankSoalNotFound
	}

	var items []CreateSoalRequest
	if err := json.NewDecoder(reader).Decode(&items); err != nil {
		return nil, fmt.Errorf("gagal decode format JSON: %w", err)
	}

	result := &ImportSoalResult{
		TotalRows: len(items),
	}

	for i, item := range items {
		item.BankSoalID = bankSoalID
		_, err := u.soalUsecase.Create(ctx, item)
		if err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:    i + 1,
				Reason: err.Error(),
			})
		} else {
			result.SuccessCount++
		}
	}

	return result, nil
}

func parseKunciIndices(kunciStr string) map[int]bool {
	res := make(map[int]bool)
	parts := strings.Split(kunciStr, ",")
	for _, p := range parts {
		clean := strings.TrimSpace(strings.ToUpper(p))
		if clean == "" {
			continue
		}
		// Check letter A=1, B=2, C=3, D=4, E=5
		if len(clean) == 1 && clean[0] >= 'A' && clean[0] <= 'Z' {
			idx := int(clean[0]-'A') + 1
			res[idx] = true
			continue
		}
		// Check integer
		if num, err := strconv.Atoi(clean); err == nil {
			res[num] = true
			continue
		}
	}
	return res
}

func (u *soalImportUsecase) ImportCSV(ctx context.Context, bankSoalID string, reader io.Reader) (*ImportSoalResult, error) {
	bs, err := u.bankSoalRepo.FindByID(ctx, bankSoalID)
	if err != nil {
		return nil, err
	}
	if bs == nil {
		return nil, ErrBankSoalNotFound
	}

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

	reqHeaders := []string{"tipe", "konten"}
	for _, reqH := range reqHeaders {
		if _, ok := headerMap[reqH]; !ok {
			return nil, fmt.Errorf("kolom wajib '%s' tidak ditemukan dalam header CSV", reqH)
		}
	}

	result := &ImportSoalResult{}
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

		tipeStr := strings.ToLower(strings.TrimSpace(record[headerMap["tipe"]]))
		konten := strings.TrimSpace(record[headerMap["konten"]])

		if tipeStr == "" || konten == "" {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:    rowNum,
				Reason: "tipe dan konten tidak boleh kosong",
			})
			continue
		}

		var tingkatKesulitan domain.TingkatKesulitan
		if idx, ok := headerMap["tingkat_kesulitan"]; ok && idx < len(record) {
			tingkatKesulitan = domain.TingkatKesulitan(strings.ToLower(strings.TrimSpace(record[idx])))
		}

		var bobotPoin int
		if idx, ok := headerMap["bobot_poin"]; ok && idx < len(record) {
			bobotPoin, _ = strconv.Atoi(strings.TrimSpace(record[idx]))
		}

		var tags string
		if idx, ok := headerMap["tags"]; ok && idx < len(record) {
			tags = strings.TrimSpace(record[idx])
		}

		var kunci string
		if idx, ok := headerMap["kunci_jawaban"]; ok && idx < len(record) {
			kunci = strings.TrimSpace(record[idx])
		}

		// Parse Opsi
		var opsiList []OpsiItemRequest

		if domain.TipeSoal(tipeStr) == domain.TipeSoalBenarSalah {
			isBenarCorrect := strings.EqualFold(kunci, "benar") || strings.EqualFold(kunci, "true") || kunci == "1" || strings.EqualFold(kunci, "a")
			opsiList = []OpsiItemRequest{
				{Konten: "Benar", IsCorrect: isBenarCorrect, Urutan: 1},
				{Konten: "Salah", IsCorrect: !isBenarCorrect, Urutan: 2},
			}
		} else if domain.TipeSoal(tipeStr) == domain.TipeSoalPG || domain.TipeSoal(tipeStr) == domain.TipeSoalPGKompleks {
			kunciMap := parseKunciIndices(kunci)
			optNum := 1
			for {
				key := fmt.Sprintf("opsi_%d", optNum)
				idx, ok := headerMap[key]
				if !ok || idx >= len(record) {
					break
				}
				optText := strings.TrimSpace(record[idx])
				if optText != "" {
					isCorrect := kunciMap[optNum]
					opsiList = append(opsiList, OpsiItemRequest{
						Konten:    optText,
						IsCorrect: isCorrect,
						Urutan:    optNum,
					})
				}
				optNum++
			}
		} else if domain.TipeSoal(tipeStr) == domain.TipeSoalIsian && kunci != "" {
			opsiList = append(opsiList, OpsiItemRequest{
				Konten:    kunci,
				IsCorrect: true,
				Urutan:    1,
			})
		}

		req := CreateSoalRequest{
			BankSoalID:       bankSoalID,
			Tipe:             domain.TipeSoal(tipeStr),
			Konten:           konten,
			TingkatKesulitan: tingkatKesulitan,
			BobotPoin:        bobotPoin,
			Tags:             tags,
			Opsi:             opsiList,
		}

		_, err = u.soalUsecase.Create(ctx, req)
		if err != nil {
			result.FailedCount++
			result.Errors = append(result.Errors, ImportRowError{
				Row:    rowNum,
				Reason: err.Error(),
			})
		} else {
			result.SuccessCount++
		}
	}

	if result.TotalRows == 0 {
		return nil, errors.New("file CSV kosong atau tidak memiliki data")
	}

	return result, nil
}
