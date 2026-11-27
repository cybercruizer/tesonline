package test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"tesonline/internal/config"
	"tesonline/internal/domain"
	"tesonline/internal/pkg/hash"
	"tesonline/internal/pkg/jwt"
	gormRepo "tesonline/internal/repository/gorm"
	"tesonline/internal/usecase"

	"github.com/stretchr/testify/require"
)

func TestExamEngineLifecycle(t *testing.T) {
	app, cfg := setupTestApp(t)
	adminToken := getAdminToken(t, app)
	db, err := config.InitDB(cfg)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	jurusan := domain.Jurusan{Kode: "EXAM", Nama: "Jurusan Ujian"}
	require.NoError(t, db.Create(&jurusan).Error)
	kelas := domain.Kelas{Nama: "XI Ujian", Tingkat: 11, JurusanID: jurusan.ID, Kapasitas: 20}
	require.NoError(t, db.Create(&kelas).Error)
	mapel := domain.Mapel{Kode: "EXAM-MATH", Nama: "Matematika"}
	require.NoError(t, db.Create(&mapel).Error)
	ruang := domain.RuangUjian{Nama: "Ruang Ujian", Kapasitas: 20, IsActive: true}
	require.NoError(t, db.Create(&ruang).Error)

	admin := domain.User{}
	require.NoError(t, db.First(&admin, "username = ?", "admin").Error)
	bank := domain.BankSoal{MapelID: mapel.ID, Nama: "Bank Ujian", CreatedBy: admin.ID}
	require.NoError(t, db.Create(&bank).Error)
	questionPG := domain.Soal{
		BankSoalID: bank.ID, Tipe: domain.TipeSoalPG, Konten: "Berapa 1 + 1?",
		BobotPoin: 10, TingkatKesulitan: domain.KesulitanMudah,
	}
	require.NoError(t, db.Create(&questionPG).Error)
	options := []domain.OpsiJawaban{
		{SoalID: questionPG.ID, Konten: "2", IsCorrect: true, Urutan: 1},
		{SoalID: questionPG.ID, Konten: "3", IsCorrect: false, Urutan: 2},
	}
	require.NoError(t, db.Create(&options).Error)
	questionEssay := domain.Soal{
		BankSoalID: bank.ID, Tipe: domain.TipeSoalEssay, Konten: "Jelaskan cara menghitung 1 + 1.",
		BobotPoin: 10, TingkatKesulitan: domain.KesulitanSedang,
	}
	require.NoError(t, db.Create(&questionEssay).Error)

	password, err := hash.HashPassword("password123")
	require.NoError(t, err)
	studentUser := domain.User{
		Username: "exam-student", PasswordHash: password, NamaLengkap: "Siswa Ujian",
		Role: domain.RoleSiswa, IsActive: true,
	}
	require.NoError(t, db.Create(&studentUser).Error)
	classID, majorID := kelas.ID, jurusan.ID
	require.NoError(t, db.Create(&domain.SiswaProfile{
		UserID: studentUser.ID, NIS: "NIS-EXAM", KelasID: &classID, JurusanID: &majorID,
	}).Error)
	guruUser := domain.User{
		Username: "exam-teacher", PasswordHash: password, NamaLengkap: "Guru Ujian",
		Role: domain.RoleGuru, IsActive: true,
	}
	require.NoError(t, db.Create(&guruUser).Error)
	guruProfile := domain.GuruProfile{UserID: guruUser.ID, NIP: "NIP-EXAM"}
	require.NoError(t, db.Create(&guruProfile).Error)
	studentTokens, err := jwt.GenerateTokenPair(studentUser.ID, studentUser.Username, string(studentUser.Role), cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL)
	require.NoError(t, err)

	startAt := time.Now().Add(-time.Minute).Truncate(time.Second)
	endAt := time.Now().Add(time.Hour).Truncate(time.Second)
	eventBody, err := json.Marshal(map[string]interface{}{
		"nama": "Ujian Engine", "mapel_id": mapel.ID, "bank_soal_id": bank.ID,
		"jumlah_soal": 2, "durasi_menit": 30, "jadwal_mulai": startAt, "jadwal_selesai": endAt,
		"acak_soal": false, "acak_opsi": false, "tampilkan_hasil": true,
		"kelas":    []map[string]interface{}{{"kelas_id": kelas.ID, "ruang_id": ruang.ID}},
		"pengawas": []map[string]interface{}{{"guru_id": guruUser.ID, "ruang_id": ruang.ID}},
	})
	require.NoError(t, err)
	resp := examRequest(t, app, http.MethodPost, "/api/v1/ujian", adminToken, eventBody)
	require.Equal(t, http.StatusCreated, resp.StatusCode)
	var eventResponse struct {
		Data domain.EventUjian `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&eventResponse))
	eventID := eventResponse.Data.ID
	require.NotEmpty(t, eventID)
	require.Len(t, eventResponse.Data.Pesertas, 1)
	require.Len(t, eventResponse.Data.Pengawas, 1)

	resp = examRequest(t, app, http.MethodPut, "/api/v1/ujian/"+eventID, adminToken, []byte(`{"nama":"Ujian Engine Revisi"}`))
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp = examRequest(t, app, http.MethodGet, "/api/v1/ujian/"+eventID, adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&eventResponse))
	require.Len(t, eventResponse.Data.Pesertas, 1, "update tanpa assignment tidak boleh menghapus peserta")
	require.Len(t, eventResponse.Data.Pengawas, 1, "update tanpa assignment tidak boleh menghapus pengawas")

	resp = examRequest(t, app, http.MethodPost, "/api/v1/ujian/"+eventID+"/activate", adminToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp = examRequest(t, app, http.MethodGet, "/api/v1/siswa/ujian", studentTokens.AccessToken, nil)
	if resp.StatusCode != http.StatusOK {
		body, _ := responseBody(resp)
		require.Equal(t, http.StatusOK, resp.StatusCode, string(body))
	}

	resp = examRequest(t, app, http.MethodPost, "/api/v1/siswa/ujian/"+eventID+"/mulai", studentTokens.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var attemptResponse struct {
		Data struct {
			Soal []struct {
				ID   string `json:"id"`
				Opsi []struct {
					ID string `json:"id"`
				} `json:"opsi"`
			} `json:"soal"`
		} `json:"data"`
	}
	body, err := responseBody(resp)
	require.NoError(t, err)
	require.NoError(t, json.Unmarshal(body, &attemptResponse))
	require.Len(t, attemptResponse.Data.Soal, 2)
	var pgID, essayID, correctOptionID string
	for _, question := range attemptResponse.Data.Soal {
		switch question.ID {
		case questionPG.ID:
			pgID = question.ID
			require.Len(t, question.Opsi, 2)
			correctOptionID = options[0].ID
		case questionEssay.ID:
			essayID = question.ID
		}
	}
	require.NotEmpty(t, pgID)
	require.NotEmpty(t, essayID)
	require.NotEmpty(t, correctOptionID)

	rawAttempt := string(body)
	require.NotContains(t, rawAttempt, `"is_correct"`, "answer key must not be sent to students")
	answerBody, err := json.Marshal(map[string]string{"soal_id": pgID, "jawaban": correctOptionID})
	require.NoError(t, err)
	resp = examRequest(t, app, http.MethodPost, "/api/v1/siswa/ujian/"+eventID+"/jawab", studentTokens.AccessToken, answerBody)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	answerBody, err = json.Marshal(map[string]string{"soal_id": essayID, "jawaban": "Penjelasan siswa"})
	require.NoError(t, err)
	resp = examRequest(t, app, http.MethodPost, "/api/v1/siswa/ujian/"+eventID+"/jawab", studentTokens.AccessToken, answerBody)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	resp = examRequest(t, app, http.MethodPost, "/api/v1/siswa/ujian/"+eventID+"/mulai", studentTokens.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resumedBody, err := responseBody(resp)
	require.NoError(t, err)
	require.Contains(t, string(resumedBody), correctOptionID, "resuming an attempt should retain the saved answer")

	resp = examRequest(t, app, http.MethodPost, "/api/v1/siswa/ujian/"+eventID+"/submit", studentTokens.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	resp = examRequest(t, app, http.MethodGet, "/api/v1/siswa/ujian/"+eventID+"/hasil", studentTokens.AccessToken, nil)
	require.Equal(t, http.StatusOK, resp.StatusCode)
	var result struct {
		Data struct {
			Status string  `json:"status"`
			Skor   float64 `json:"skor"`
		} `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resp.Body).Decode(&result))
	require.Equal(t, string(domain.StatusPesertaSelesai), result.Data.Status)
	require.InDelta(t, 50, result.Data.Skor, 0.01)

	gradeBody, err := json.Marshal(map[string]interface{}{"soal_id": essayID, "poin": 10})
	require.NoError(t, err)
	participantsResp := examRequest(t, app, http.MethodGet, "/api/v1/ujian/"+eventID+"/peserta", adminToken, nil)
	require.Equal(t, http.StatusOK, participantsResp.StatusCode)
	var participants struct {
		Data []domain.EventPeserta `json:"data"`
	}
	require.NoError(t, json.NewDecoder(participantsResp.Body).Decode(&participants))
	require.Len(t, participants.Data, 1)
	gradePath := fmt.Sprintf("/api/v1/ujian/%s/peserta/%s/nilai", eventID, participants.Data[0].ID)
	resp = examRequest(t, app, http.MethodPost, gradePath, adminToken, gradeBody)
	require.Equal(t, http.StatusOK, resp.StatusCode)

	resultsResp := examRequest(t, app, http.MethodGet, "/api/v1/ujian/"+eventID+"/hasil", adminToken, nil)
	require.Equal(t, http.StatusOK, resultsResp.StatusCode)
	var gradedResults struct {
		Data []domain.EventPeserta `json:"data"`
	}
	require.NoError(t, json.NewDecoder(resultsResp.Body).Decode(&gradedResults))
	require.Len(t, gradedResults.Data, 1)
	require.InDelta(t, 100, gradedResults.Data[0].Skor, 0.01)
	require.Equal(t, domain.StatusUjianGraded, gradedResults.Data[0].Event.Status)

	engine := usecase.NewExamUsecase(gormRepo.NewExamRepository(db))
	now := time.Now().Truncate(time.Second)
	autoEvent, err := engine.Create(context.Background(), admin.ID, usecase.CreateEventRequest{
		Nama: "Ujian Auto Submit", MapelID: mapel.ID, BankSoalID: bank.ID,
		JumlahSoal: 2, DurasiMenit: 1, JadwalMulai: now.Add(-time.Second), JadwalSelesai: now.Add(time.Hour),
		Kelas: []gormRepo.KelasAssignment{{KelasID: kelas.ID, RuangID: &ruang.ID}},
	})
	require.NoError(t, err)
	studentEvents, err := engine.StudentEvents(context.Background(), studentUser.ID)
	require.NoError(t, err)
	require.Len(t, studentEvents, 1, "draft events must not appear in the student's exam list")
	_, err = engine.Activate(context.Background(), autoEvent.ID, now)
	require.NoError(t, err)
	_, err = engine.Start(context.Background(), autoEvent.ID, studentUser.ID, now)
	require.NoError(t, err)
	err = engine.SaveAnswer(context.Background(), autoEvent.ID, studentUser.ID, usecase.AnswerRequest{
		SoalID: questionPG.ID, Jawaban: options[0].ID,
	}, now.Add(2*time.Minute))
	require.ErrorIs(t, err, usecase.ErrAttemptFinished, "expired attempts must auto-submit")
	autoParticipant, err := gormRepo.NewExamRepository(db).FindParticipant(context.Background(), autoEvent.ID, studentUser.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusPesertaSelesai, autoParticipant.Status)
	autoEvent, err = engine.GetByID(context.Background(), autoEvent.ID)
	require.NoError(t, err)
	require.Equal(t, domain.StatusUjianGraded, autoEvent.Status, "objective-only attempts should be graded automatically")
}

func examRequest(t *testing.T, app interface {
	Test(*http.Request, ...int) (*http.Response, error)
}, method, path, token string, body []byte) *http.Response {
	t.Helper()
	request := httptest.NewRequest(method, path, bytes.NewReader(body))
	if body != nil {
		request.Header.Set("Content-Type", "application/json")
	}
	request.Header.Set("Authorization", "Bearer "+token)
	resp, err := app.Test(request)
	if err != nil {
		t.Fatal(err)
	}
	return resp
}

func responseBody(resp *http.Response) ([]byte, error) {
	defer resp.Body.Close()
	var body bytes.Buffer
	_, err := body.ReadFrom(resp.Body)
	return body.Bytes(), err
}
