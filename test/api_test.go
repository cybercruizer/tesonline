package test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"tesonline/internal/config"
	httpDelivery "tesonline/internal/delivery/http"
	"tesonline/internal/delivery/http/handler"
	"tesonline/internal/domain"
	gormRepo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/gofiber/fiber/v2"
	"github.com/stretchr/testify/assert"
)

func setupTestApp(t *testing.T) (*fiber.App, *config.Config) {
	testDBName := fmt.Sprintf("test_%d.db", time.Now().UnixNano())
	t.Cleanup(func() {
		_ = os.Remove(testDBName)
		_ = os.Remove(testDBName + "-shm")
		_ = os.Remove(testDBName + "-wal")
	})

	cfg := &config.Config{
		AppName:       "tesonline-test",
		AppPort:       "8080",
		AppEnv:        "test",
		DBDriver:      "sqlite",
		DBName:        testDBName,
		JWTSecret:     "test-secret-key-123",
		JWTAccessTTL:  15 * time.Minute,
		JWTRefreshTTL: 7 * 24 * time.Hour,
		UploadDir:     t.TempDir(),
	}

	db, err := config.InitDB(cfg)
	assert.NoError(t, err)
	sqlDB, err := db.DB()
	assert.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	err = config.AutoMigrate(db)
	assert.NoError(t, err)

	userRepo := gormRepo.NewUserRepository(db)
	jurusanRepo := gormRepo.NewJurusanRepository(db)
	kelasRepo := gormRepo.NewKelasRepository(db)
	mapelRepo := gormRepo.NewMapelRepository(db)
	ruangRepo := gormRepo.NewRuangRepository(db)

	bankSoalRepo := gormRepo.NewBankSoalRepository(db)
	soalRepo := gormRepo.NewSoalRepository(db)
	examRepo := gormRepo.NewExamRepository(db)

	authUsecase := usecase.NewAuthUsecase(userRepo, cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	userUsecase := usecase.NewUserUsecase(userRepo)
	jurusanUsecase := usecase.NewJurusanUsecase(jurusanRepo)
	kelasUsecase := usecase.NewKelasUsecase(kelasRepo, jurusanRepo)
	mapelUsecase := usecase.NewMapelUsecase(mapelRepo)
	ruangUsecase := usecase.NewRuangUsecase(ruangRepo)
	siswaImportUsecase := usecase.NewSiswaImportUsecase(userRepo, kelasRepo, jurusanRepo)
	bankSoalUsecase := usecase.NewBankSoalUsecase(bankSoalRepo, mapelRepo)
	soalUsecase := usecase.NewSoalUsecase(soalRepo, bankSoalRepo)
	soalImportUsecase := usecase.NewSoalImportUsecase(soalUsecase, bankSoalRepo)
	examUsecase := usecase.NewExamUsecase(examRepo)
	proctorUsecase := usecase.NewProctorUsecase(examUsecase, gormRepo.NewProctorRepository(db))
	proctorHub := httpDelivery.NewProctorHub()

	handlers := &httpDelivery.Handlers{
		Auth:             handler.NewAuthHandler(authUsecase),
		User:             handler.NewUserHandler(userUsecase),
		Jurusan:          handler.NewJurusanHandler(jurusanUsecase),
		Kelas:            handler.NewKelasHandler(kelasUsecase),
		Mapel:            handler.NewMapelHandler(mapelUsecase),
		Ruang:            handler.NewRuangHandler(ruangUsecase),
		Import:           handler.NewSiswaImportHandler(siswaImportUsecase),
		BankSoal:         handler.NewBankSoalHandler(bankSoalUsecase),
		Soal:             handler.NewSoalHandler(soalUsecase, soalImportUsecase),
		Exam:             handler.NewExamHandler(examUsecase),
		Upload:           handler.NewUploadHandler(cfg),
		Proctor:          handler.NewProctorHandler(proctorUsecase),
		ProctorHub:       proctorHub,
		ProctorWebsocket: httpDelivery.NewProctorWebsocketHandler(proctorHub, proctorUsecase),
	}

	app := httpDelivery.SetupRouter(cfg, handlers)
	return app, cfg
}

func getAdminToken(t *testing.T, app *fiber.App) string {
	loginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)

	var loginResult struct {
		Data struct {
			Tokens struct {
				AccessToken string `json:"access_token"`
			} `json:"tokens"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&loginResult)
	return loginResult.Data.Tokens.AccessToken
}

func TestHealthCheck(t *testing.T) {
	app, _ := setupTestApp(t)

	req := httptest.NewRequest(http.MethodGet, "/health", nil)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestAuthFlow(t *testing.T) {
	app, _ := setupTestApp(t)

	// 1. Login with invalid password
	invalidLoginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "wrongpassword",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(invalidLoginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// 2. Login with valid default admin credentials
	validLoginBody, _ := json.Marshal(map[string]string{
		"username": "admin",
		"password": "admin123",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(validLoginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var loginResult struct {
		Success bool `json:"success"`
		Data    struct {
			Tokens struct {
				AccessToken  string `json:"access_token"`
				RefreshToken string `json:"refresh_token"`
			} `json:"tokens"`
		} `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&loginResult)
	assert.NoError(t, err)
	assert.True(t, loginResult.Success)
	assert.NotEmpty(t, loginResult.Data.Tokens.AccessToken)
	assert.NotEmpty(t, loginResult.Data.Tokens.RefreshToken)

	accessToken := loginResult.Data.Tokens.AccessToken
	refreshToken := loginResult.Data.Tokens.RefreshToken

	// 3. Get /me without token -> 401 Unauthorized
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusUnauthorized, resp.StatusCode)

	// 4. Get /me with token -> 200 OK
	req = httptest.NewRequest(http.MethodGet, "/api/v1/auth/me", nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var meResult struct {
		Success bool `json:"success"`
		Data    struct {
			Username string      `json:"username"`
			Role     domain.Role `json:"role"`
		} `json:"data"`
	}
	err = json.NewDecoder(resp.Body).Decode(&meResult)
	assert.NoError(t, err)
	assert.Equal(t, "admin", meResult.Data.Username)
	assert.Equal(t, domain.RoleAdmin, meResult.Data.Role)

	// 5. Refresh token -> 200 OK
	refreshBody, _ := json.Marshal(map[string]string{
		"refresh_token": refreshToken,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/refresh", bytes.NewReader(refreshBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestUserManagementCRUD(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// 1. Create a new Guru
	createGuruBody, _ := json.Marshal(map[string]interface{}{
		"username":     "guru_budi",
		"password":     "password123",
		"nama_lengkap": "Budi Santoso, S.Pd",
		"role":         "guru",
		"nip":          "198501012010011001",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(createGuruBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var guruResult struct {
		Data struct {
			ID          string `json:"id"`
			Username    string `json:"username"`
			GuruProfile struct {
				NIP string `json:"nip"`
			} `json:"guru_profile"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&guruResult)
	guruID := guruResult.Data.ID
	assert.NotEmpty(t, guruID)

	// 2. Create a new Siswa
	createSiswaBody, _ := json.Marshal(map[string]interface{}{
		"username":     "siswa_ani",
		"password":     "password123",
		"nama_lengkap": "Ani Wijaya",
		"role":         "siswa",
		"nis":          "12345",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(createSiswaBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// 3. Duplicate username should fail
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(createGuruBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 4. Update Guru
	updateBody, _ := json.Marshal(map[string]interface{}{
		"nama_lengkap": "Budi Santoso, M.Pd",
		"nip":          "198501012010011999",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/users/"+guruID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 5. Delete Guru by Admin
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/users/"+guruID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestJurusanCRUD(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// 1. Create Jurusan
	body, _ := json.Marshal(map[string]string{
		"kode":      "RPL",
		"nama":      "Rekayasa Perangkat Lunak",
		"deskripsi": "Kompetensi keahlian software engineering",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jurusan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var createRes struct {
		Data struct {
			ID   string `json:"id"`
			Kode string `json:"kode"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&createRes)
	jurusanID := createRes.Data.ID
	assert.NotEmpty(t, jurusanID)
	assert.Equal(t, "RPL", createRes.Data.Kode)

	// 2. Duplicate kode should fail
	req = httptest.NewRequest(http.MethodPost, "/api/v1/jurusan", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 3. Get Jurusan by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/jurusan/"+jurusanID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 4. Update Jurusan
	updateBody, _ := json.Marshal(map[string]string{
		"nama": "Pengembangan Perangkat Lunak dan Gim (PPLG)",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/jurusan/"+jurusanID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 5. Get All Jurusan
	req = httptest.NewRequest(http.MethodGet, "/api/v1/jurusan?page=1&limit=10", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 6. Delete Jurusan
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/jurusan/"+jurusanID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestKelasCRUD(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// Create Jurusan first
	jBody, _ := json.Marshal(map[string]string{
		"kode": "TKJ",
		"nama": "Teknik Komputer dan Jaringan",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jurusan", bytes.NewReader(jBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ := app.Test(req)
	var jRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&jRes)
	jurusanID := jRes.Data.ID

	// 1. Create Kelas with valid jurusan
	kBody, _ := json.Marshal(map[string]interface{}{
		"nama":       "X TKJ 1",
		"tingkat":    10,
		"jurusan_id": jurusanID,
		"kapasitas":  36,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/kelas", bytes.NewReader(kBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var kRes struct {
		Data struct {
			ID   string `json:"id"`
			Nama string `json:"nama"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&kRes)
	kelasID := kRes.Data.ID
	assert.NotEmpty(t, kelasID)

	// 2. Create Kelas with invalid jurusan -> 400
	kInvalidBody, _ := json.Marshal(map[string]interface{}{
		"nama":       "X Invalid",
		"tingkat":    10,
		"jurusan_id": "non-existent-uuid",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/kelas", bytes.NewReader(kInvalidBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 3. Get All Kelas with filter
	req = httptest.NewRequest(http.MethodGet, "/api/v1/kelas?jurusan_id="+jurusanID+"&tingkat=10", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 4. Update Kelas
	updateBody, _ := json.Marshal(map[string]interface{}{
		"kapasitas": 40,
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/kelas/"+kelasID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 5. Delete Kelas
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/kelas/"+kelasID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMapelCRUD(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// Create Jurusan
	jBody, _ := json.Marshal(map[string]string{
		"kode": "MM",
		"nama": "Multimedia",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jurusan", bytes.NewReader(jBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ := app.Test(req)
	var jRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&jRes)
	jurusanID := jRes.Data.ID

	// Create Guru
	gBody, _ := json.Marshal(map[string]interface{}{
		"username":     "guru_desain",
		"password":     "password123",
		"nama_lengkap": "Guru Desain Grafis",
		"role":         "guru",
		"nip":          "199001012015011002",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/users", bytes.NewReader(gBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	var gRes struct {
		Data struct {
			GuruProfile struct {
				ID string `json:"id"`
			} `json:"guru_profile"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&gRes)
	guruProfileID := gRes.Data.GuruProfile.ID

	// 1. Create Mapel with Jurusan and Guru association
	mBody, _ := json.Marshal(map[string]interface{}{
		"kode":        "DG",
		"nama":        "Desain Grafis Percetakan",
		"kelompok":    "C3",
		"jurusan_ids": []string{jurusanID},
		"guru_ids":    []string{guruProfileID},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/mapel", bytes.NewReader(mBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var mRes struct {
		Data struct {
			ID       string `json:"id"`
			Kode     string `json:"kode"`
			Jurusans []struct {
				ID string `json:"id"`
			} `json:"jurusans"`
			Gurus []struct {
				ID string `json:"id"`
			} `json:"gurus"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&mRes)
	mapelID := mRes.Data.ID
	assert.NotEmpty(t, mapelID)
	assert.Equal(t, "DG", mRes.Data.Kode)
	assert.Len(t, mRes.Data.Jurusans, 1)
	assert.Len(t, mRes.Data.Gurus, 1)

	// 2. Duplicate kode should fail
	req = httptest.NewRequest(http.MethodPost, "/api/v1/mapel", bytes.NewReader(mBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 3. Get Mapel by ID
	req = httptest.NewRequest(http.MethodGet, "/api/v1/mapel/"+mapelID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 4. Update Mapel
	updateBody, _ := json.Marshal(map[string]interface{}{
		"nama": "Desain Media Interaktif",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/mapel/"+mapelID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 5. Delete Mapel
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/mapel/"+mapelID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestRuangUjianCRUD(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// 1. Create Ruang Ujian
	body, _ := json.Marshal(map[string]interface{}{
		"nama":      "Lab Komputer 1",
		"lokasi":    "Gedung B Lantai 2",
		"kapasitas": 36,
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/ruang", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var createRes struct {
		Data struct {
			ID   string `json:"id"`
			Nama string `json:"nama"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&createRes)
	ruangID := createRes.Data.ID
	assert.NotEmpty(t, ruangID)

	// 2. Duplicate nama should fail
	req = httptest.NewRequest(http.MethodPost, "/api/v1/ruang", bytes.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 3. Get All Ruang
	req = httptest.NewRequest(http.MethodGet, "/api/v1/ruang?is_active=true", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 4. Update Ruang
	updateBody, _ := json.Marshal(map[string]interface{}{
		"kapasitas": 40,
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/ruang/"+ruangID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 5. Delete Ruang
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/ruang/"+ruangID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestImportSiswaCSV(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// Create Jurusan & Kelas to test auto-relation by name/kode
	jBody, _ := json.Marshal(map[string]string{
		"kode": "TKJ",
		"nama": "Teknik Komputer Jaringan",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/jurusan", bytes.NewReader(jBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ := app.Test(req)
	var jRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&jRes)
	jurusanID := jRes.Data.ID

	kBody, _ := json.Marshal(map[string]interface{}{
		"nama":       "X TKJ 1",
		"tingkat":    10,
		"jurusan_id": jurusanID,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/kelas", bytes.NewReader(kBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	_, _ = app.Test(req)

	// CSV content: 2 valid rows, 1 row with short password, 1 row with duplicate username
	csvContent := "username,password,nama_lengkap,nis,kelas,jurusan\n" +
		"siswa1,pass123,Siswa Pertama,NIS001,X TKJ 1,TKJ\n" +
		"siswa2,pass456,Siswa Kedua,NIS002,X TKJ 1,TKJ\n" +
		"siswa3,123,Siswa Tiga,NIS003,X TKJ 1,TKJ\n" + // short password (<6)
		"siswa1,pass999,Siswa Duplikat,NIS004,X TKJ 1,TKJ\n" // duplicate username

	// Test 1: Upload via raw CSV text body
	req = httptest.NewRequest(http.MethodPost, "/api/v1/siswa/import", strings.NewReader(csvContent))
	req.Header.Set("Content-Type", "text/csv")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var importResult struct {
		Data struct {
			TotalRows    int `json:"total_rows"`
			SuccessCount int `json:"success_count"`
			FailedCount  int `json:"failed_count"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&importResult)
	assert.Equal(t, 4, importResult.Data.TotalRows)
	assert.Equal(t, 2, importResult.Data.SuccessCount)
	assert.Equal(t, 2, importResult.Data.FailedCount)

	// Test 2: Login with one of imported students
	loginBody, _ := json.Marshal(map[string]string{
		"username": "siswa1",
		"password": "pass123",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", bytes.NewReader(loginBody))
	req.Header.Set("Content-Type", "application/json")
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Test 3: Multipart form file upload
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	part, _ := w.CreateFormFile("file", "students.csv")
	multipartCSV := "username,password,nama_lengkap,nis,kelas,jurusan\n" +
		"siswa_form,pass1234,Siswa Form Upload,NIS099,X TKJ 1,TKJ\n"
	_, _ = part.Write([]byte(multipartCSV))
	_ = w.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/v1/siswa/import", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestMultiDBDriverValidation(t *testing.T) {
	// Unsupported driver should return error
	cfg := &config.Config{
		DBDriver: "oracle",
	}
	_, err := config.InitDB(cfg)
	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unsupported DB_DRIVER")
}

func TestBankSoalCRUD(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// Create Mapel first
	mBody, _ := json.Marshal(map[string]string{
		"kode": "BIO",
		"nama": "Biologi",
	})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mapel", bytes.NewReader(mBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ := app.Test(req)
	var mRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&mRes)
	mapelID := mRes.Data.ID

	// 1. Create Bank Soal with valid mapel
	bsBody, _ := json.Marshal(map[string]string{
		"mapel_id":  mapelID,
		"nama":      "Bank Soal UTS Biologi Semester 1",
		"deskripsi": "Kumpulan soal genetika dan sel",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal", bytes.NewReader(bsBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var bsRes struct {
		Data struct {
			ID   string `json:"id"`
			Nama string `json:"nama"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bsRes)
	bankSoalID := bsRes.Data.ID
	assert.NotEmpty(t, bankSoalID)

	// 2. Create Bank Soal with invalid mapel -> 400
	bsInvalidBody, _ := json.Marshal(map[string]string{
		"mapel_id": "non-existent-mapel-id",
		"nama":     "Bank Soal Invalid",
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal", bytes.NewReader(bsInvalidBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 3. Get Bank Soal by ID (returns total_soal)
	req = httptest.NewRequest(http.MethodGet, "/api/v1/bank-soal/"+bankSoalID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var detailRes struct {
		Data struct {
			ID        string `json:"id"`
			TotalSoal int64  `json:"total_soal"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&detailRes)
	assert.Equal(t, bankSoalID, detailRes.Data.ID)
	assert.Equal(t, int64(0), detailRes.Data.TotalSoal)

	// 4. Update Bank Soal
	updateBody, _ := json.Marshal(map[string]string{
		"nama": "Bank Soal UTS Biologi (Revisi)",
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/bank-soal/"+bankSoalID, bytes.NewReader(updateBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 5. Get All Bank Soal
	req = httptest.NewRequest(http.MethodGet, "/api/v1/bank-soal?mapel_id="+mapelID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 6. Delete Bank Soal
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/bank-soal/"+bankSoalID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSoalCRUDAndValidation(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// Create Mapel & Bank Soal
	mBody, _ := json.Marshal(map[string]string{"kode": "KIM", "nama": "Kimia"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mapel", bytes.NewReader(mBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ := app.Test(req)
	var mRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&mRes)

	bsBody, _ := json.Marshal(map[string]string{"mapel_id": mRes.Data.ID, "nama": "Bank Soal Kimia Dasar"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal", bytes.NewReader(bsBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	var bsRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bsRes)
	bankSoalID := bsRes.Data.ID

	// 1. Validation: PG with 0 correct answers fails -> 400
	invalidPG, _ := json.Marshal(map[string]interface{}{
		"tipe":   "pg",
		"konten": "Unsur H memiliki nomor atom berapa?",
		"opsi": []map[string]interface{}{
			{"konten": "1", "is_correct": false},
			{"konten": "2", "is_correct": false},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal", bytes.NewReader(invalidPG))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 2. Validation: PG with 2 correct answers fails -> 400
	invalidPG2, _ := json.Marshal(map[string]interface{}{
		"tipe":   "pg",
		"konten": "Unsur H memiliki nomor atom berapa?",
		"opsi": []map[string]interface{}{
			{"konten": "1", "is_correct": true},
			{"konten": "Satu", "is_correct": true},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal", bytes.NewReader(invalidPG2))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)

	// 3. Create Valid PG Soal
	validPG, _ := json.Marshal(map[string]interface{}{
		"tipe":              "pg",
		"konten":            "Lambang kimia untuk Emas adalah?",
		"tingkat_kesulitan": "mudah",
		"bobot_poin":        10,
		"tags":              "unsur,kimia",
		"opsi": []map[string]interface{}{
			{"konten": "Au", "is_correct": true, "urutan": 1},
			{"konten": "Ag", "is_correct": false, "urutan": 2},
			{"konten": "Fe", "is_correct": false, "urutan": 3},
			{"konten": "Cu", "is_correct": false, "urutan": 4},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal", bytes.NewReader(validPG))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var pgRes struct {
		Data struct {
			ID   string `json:"id"`
			Opsi []struct {
				ID        string `json:"id"`
				Konten    string `json:"konten"`
				IsCorrect bool   `json:"is_correct"`
			} `json:"opsi"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&pgRes)
	soalID := pgRes.Data.ID
	assert.NotEmpty(t, soalID)
	assert.Len(t, pgRes.Data.Opsi, 4)

	// 4. Create PG Kompleks (multiple correct options)
	validPGKompleks, _ := json.Marshal(map[string]interface{}{
		"tipe":              "pg_kompleks",
		"konten":            "Pilihlah yang termasuk gas mulia!",
		"tingkat_kesulitan": "sedang",
		"bobot_poin":        15,
		"opsi": []map[string]interface{}{
			{"konten": "Helium (He)", "is_correct": true},
			{"konten": "Neon (Ne)", "is_correct": true},
			{"konten": "Oksigen (O)", "is_correct": false},
			{"konten": "Argon (Ar)", "is_correct": true},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal", bytes.NewReader(validPGKompleks))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// 5. Create Benar/Salah Soal
	validBS, _ := json.Marshal(map[string]interface{}{
		"tipe":              "benar_salah",
		"konten":            "Air memiliki rumus molekul H2O.",
		"tingkat_kesulitan": "mudah",
		"bobot_poin":        5,
		"opsi": []map[string]interface{}{
			{"konten": "Benar", "is_correct": true},
			{"konten": "Salah", "is_correct": false},
		},
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal", bytes.NewReader(validBS))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// 6. Create Essay Soal
	validEssay, _ := json.Marshal(map[string]interface{}{
		"tipe":              "essay",
		"konten":            "Jelaskan hukum kekekalan massa Lavoisier!",
		"tingkat_kesulitan": "sulit",
		"bobot_poin":        20,
	})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal", bytes.NewReader(validEssay))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	// 7. Get All Soal with filters
	req = httptest.NewRequest(http.MethodGet, "/api/v1/bank-soal/"+bankSoalID+"/soal?tipe=pg", nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 8. Update Soal
	updateSoalBody, _ := json.Marshal(map[string]interface{}{
		"konten":     "Lambang kimia untuk Emas murni adalah?",
		"bobot_poin": 12,
	})
	req = httptest.NewRequest(http.MethodPut, "/api/v1/bank-soal/"+bankSoalID+"/soal/"+soalID, bytes.NewReader(updateSoalBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// 9. Delete Soal
	req = httptest.NewRequest(http.MethodDelete, "/api/v1/bank-soal/"+bankSoalID+"/soal/"+soalID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)
}

func TestSoalImportCSVAndJSON(t *testing.T) {
	app, _ := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// Create Mapel & Bank Soal
	mBody, _ := json.Marshal(map[string]string{"kode": "FIS", "nama": "Fisika"})
	req := httptest.NewRequest(http.MethodPost, "/api/v1/mapel", bytes.NewReader(mBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ := app.Test(req)
	var mRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&mRes)

	bsBody, _ := json.Marshal(map[string]string{"mapel_id": mRes.Data.ID, "nama": "Bank Soal Fisika"})
	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal", bytes.NewReader(bsBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, _ = app.Test(req)
	var bsRes struct {
		Data struct {
			ID string `json:"id"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bsRes)
	bankSoalID := bsRes.Data.ID

	// 1. Import Soal via CSV text
	csvContent := "tipe,konten,tingkat_kesulitan,bobot_poin,tags,opsi_1,opsi_2,opsi_3,opsi_4,kunci_jawaban\n" +
		"pg,Satuan gaya menurut SI adalah?,mudah,10,gaya,Joule,Newton,Watt,Pascal,B\n" +
		"benar_salah,Kecepatan adalah besaran vektor.,mudah,5,kinematika,,,,Benar\n" +
		"essay,Sebutkan bunyi hukum I Newton!,sedang,15,newton,,,,,\n"

	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal/import", strings.NewReader(csvContent))
	req.Header.Set("Content-Type", "text/csv")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	var csvImportRes struct {
		Data struct {
			TotalRows    int `json:"total_rows"`
			SuccessCount int `json:"success_count"`
			FailedCount  int `json:"failed_count"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&csvImportRes)
	assert.Equal(t, 3, csvImportRes.Data.TotalRows)
	assert.Equal(t, 3, csvImportRes.Data.SuccessCount)

	// 2. Import Soal via JSON body
	jsonItems := []map[string]interface{}{
		{
			"tipe":              "pg",
			"konten":            "Satuan daya menurut SI adalah?",
			"tingkat_kesulitan": "mudah",
			"bobot_poin":        10,
			"opsi": []map[string]interface{}{
				{"konten": "Watt", "is_correct": true},
				{"konten": "Joule", "is_correct": false},
			},
		},
	}
	jsonBody, _ := json.Marshal(jsonItems)

	req = httptest.NewRequest(http.MethodPost, "/api/v1/bank-soal/"+bankSoalID+"/soal/import", bytes.NewReader(jsonBody))
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusOK, resp.StatusCode)

	// Verify total soal in bank soal is now 4
	req = httptest.NewRequest(http.MethodGet, "/api/v1/bank-soal/"+bankSoalID, nil)
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	var bsDetail struct {
		Data struct {
			TotalSoal int64 `json:"total_soal"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&bsDetail)
	assert.Equal(t, int64(4), bsDetail.Data.TotalSoal)
}

func TestMediaUpload(t *testing.T) {
	app, cfg := setupTestApp(t)
	adminToken := getAdminToken(t, app)

	// 1. Upload valid image (fake png content)
	var b bytes.Buffer
	w := multipart.NewWriter(&b)
	part, _ := w.CreateFormFile("file", "diagram.png")
	_, _ = part.Write([]byte("fake-png-binary-content"))
	_ = w.Close()

	req := httptest.NewRequest(http.MethodPost, "/api/v1/upload", &b)
	req.Header.Set("Content-Type", w.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err := app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusCreated, resp.StatusCode)

	var uploadRes struct {
		Data struct {
			URL      string `json:"url"`
			Filename string `json:"filename"`
		} `json:"data"`
	}
	_ = json.NewDecoder(resp.Body).Decode(&uploadRes)
	assert.NotEmpty(t, uploadRes.Data.URL)
	assert.Contains(t, uploadRes.Data.URL, "/uploads/")

	// Clean up uploaded file
	t.Cleanup(func() {
		_ = os.Remove(cfg.UploadDir + "/" + uploadRes.Data.Filename)
	})

	// 2. Upload invalid file extension -> 400
	var bInvalid bytes.Buffer
	wInvalid := multipart.NewWriter(&bInvalid)
	partInv, _ := wInvalid.CreateFormFile("file", "dangerous.exe")
	_, _ = partInv.Write([]byte("binary"))
	_ = wInvalid.Close()

	req = httptest.NewRequest(http.MethodPost, "/api/v1/upload", &bInvalid)
	req.Header.Set("Content-Type", wInvalid.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+adminToken)
	resp, err = app.Test(req)
	assert.NoError(t, err)
	assert.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
