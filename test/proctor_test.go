package test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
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

func TestProctorRoomScopeAndControls(t *testing.T) {
	app, cfg := setupTestApp(t)
	db, err := config.InitDB(cfg)
	require.NoError(t, err)
	sqlDB, err := db.DB()
	require.NoError(t, err)
	t.Cleanup(func() { _ = sqlDB.Close() })

	major := domain.Jurusan{Kode: "PROCTOR", Nama: "Jurusan Proctor"}
	require.NoError(t, db.Create(&major).Error)
	roomA := domain.RuangUjian{Nama: "Ruang A", Kapasitas: 20, IsActive: true}
	roomB := domain.RuangUjian{Nama: "Ruang B", Kapasitas: 20, IsActive: true}
	require.NoError(t, db.Create(&roomA).Error)
	require.NoError(t, db.Create(&roomB).Error)
	classA := domain.Kelas{Nama: "Kelas A", Tingkat: 10, JurusanID: major.ID, Kapasitas: 20}
	classB := domain.Kelas{Nama: "Kelas B", Tingkat: 10, JurusanID: major.ID, Kapasitas: 20}
	require.NoError(t, db.Create(&classA).Error)
	require.NoError(t, db.Create(&classB).Error)
	mapel := domain.Mapel{Kode: "PROCTOR-MAPEL", Nama: "Mata Pelajaran"}
	require.NoError(t, db.Create(&mapel).Error)
	admin := domain.User{}
	require.NoError(t, db.First(&admin, "username = ?", "admin").Error)
	bank := domain.BankSoal{MapelID: mapel.ID, Nama: "Bank Proctor", CreatedBy: admin.ID}
	require.NoError(t, db.Create(&bank).Error)
	question := domain.Soal{
		BankSoalID: bank.ID, Tipe: domain.TipeSoalPG, Konten: "Pertanyaan ujian",
		BobotPoin: 10, TingkatKesulitan: domain.KesulitanMudah,
	}
	require.NoError(t, db.Create(&question).Error)
	require.NoError(t, db.Create(&domain.OpsiJawaban{
		SoalID: question.ID, Konten: "Jawaban benar", IsCorrect: true, Urutan: 1,
	}).Error)
	require.NoError(t, db.Create(&domain.OpsiJawaban{
		SoalID: question.ID, Konten: "Jawaban salah", IsCorrect: false, Urutan: 2,
	}).Error)

	password, err := hash.HashPassword("password123")
	require.NoError(t, err)
	teacher := domain.User{
		Username: "proctor-teacher", PasswordHash: password,
		NamaLengkap: "Guru Pengawas", Role: domain.RoleGuru, IsActive: true,
	}
	require.NoError(t, db.Create(&teacher).Error)
	require.NoError(t, db.Create(&domain.GuruProfile{UserID: teacher.ID, NIP: "PROCTOR-NIP"}).Error)
	teacherTokens, err := jwt.GenerateTokenPair(
		teacher.ID, teacher.Username, string(teacher.Role), cfg.JWTSecret, cfg.JWTAccessTTL, cfg.JWTRefreshTTL,
	)
	require.NoError(t, err)

	studentIDs := make([]string, 0, 3)
	for index, classID := range []string{classA.ID, classA.ID, classB.ID} {
		student := domain.User{
			Username: fmt.Sprintf("proctor-student-%d", index+1), PasswordHash: password,
			NamaLengkap: fmt.Sprintf("Siswa %d", index+1), Role: domain.RoleSiswa, IsActive: true,
		}
		require.NoError(t, db.Create(&student).Error)
		require.NoError(t, db.Create(&domain.SiswaProfile{
			UserID: student.ID, NIS: fmt.Sprintf("PROCTOR-NIS-%d", index+1),
			KelasID: &classID,
		}).Error)
		studentIDs = append(studentIDs, student.ID)
	}

	examUsecase := usecase.NewExamUsecase(gormRepo.NewExamRepository(db))
	startAt := time.Now().Add(-time.Hour).Truncate(time.Second)
	endAt := time.Now().Add(time.Hour).Truncate(time.Second)
	tolerance := 1
	event, err := examUsecase.Create(context.Background(), admin.ID, usecase.CreateEventRequest{
		Nama: "Ujian Pengawasan", MapelID: mapel.ID, BankSoalID: bank.ID,
		JumlahSoal: 1, DurasiMenit: 30, JadwalMulai: startAt, JadwalSelesai: endAt,
		ToleransiTabSwitch: &tolerance,
		Kelas: []gormRepo.KelasAssignment{
			{KelasID: classA.ID, RuangID: &roomA.ID},
			{KelasID: classB.ID, RuangID: &roomB.ID},
		},
		Pengawas: []gormRepo.PengawasAssignment{{GuruID: teacher.ID, RuangID: &roomA.ID}},
	})
	require.NoError(t, err)
	_, err = examUsecase.Activate(context.Background(), event.ID, time.Now())
	require.NoError(t, err)
	for _, studentID := range studentIDs {
		_, err = examUsecase.Start(context.Background(), event.ID, studentID, time.Now())
		require.NoError(t, err)
	}

	dashboardResponse := examRequest(t, app, http.MethodGet,
		"/api/v1/ujian/"+event.ID+"/pengawas/", teacherTokens.AccessToken, nil)
	require.Equal(t, http.StatusOK, dashboardResponse.StatusCode)
	dashboardBody, err := responseBody(dashboardResponse)
	require.NoError(t, err)
	var dashboard struct {
		Data struct {
			Summary struct {
				Total int `json:"total"`
				Rooms []struct {
					RuangID string `json:"ruang_id"`
				} `json:"rooms"`
			} `json:"summary"`
			Participants []domain.EventPeserta `json:"participants"`
		} `json:"data"`
	}
	require.NoError(t, json.Unmarshal(dashboardBody, &dashboard))
	require.Equal(t, 2, dashboard.Data.Summary.Total, "the assigned teacher sees only participants in their room")
	require.Len(t, dashboard.Data.Summary.Rooms, 1)
	require.Equal(t, roomA.ID, dashboard.Data.Summary.Rooms[0].RuangID)
	require.Len(t, dashboard.Data.Participants, 2)
	require.NotContains(t, string(dashboardBody), `"jawaban"`, "proctor dashboard must not expose student answer content")

	var roomAParticipants []domain.EventPeserta
	require.NoError(t, db.Where("event_id = ? AND ruang_id = ?", event.ID, roomA.ID).Find(&roomAParticipants).Error)
	require.Len(t, roomAParticipants, 2)

	extendPath := fmt.Sprintf("/api/v1/ujian/%s/pengawas/peserta/%s/perpanjang-waktu", event.ID, roomAParticipants[0].ID)
	extendResponse := examRequest(t, app, http.MethodPost, extendPath, teacherTokens.AccessToken, []byte(`{"minutes":10}`))
	require.Equal(t, http.StatusOK, extendResponse.StatusCode)
	var extended domain.EventPeserta
	require.NoError(t, db.First(&extended, "id = ?", roomAParticipants[0].ID).Error)
	require.Equal(t, 600, extended.TambahanWaktuDetik)

	forceSubmitPath := fmt.Sprintf("/api/v1/ujian/%s/pengawas/peserta/%s/force-submit", event.ID, roomAParticipants[0].ID)
	forceSubmitResponse := examRequest(t, app, http.MethodPost, forceSubmitPath, teacherTokens.AccessToken, nil)
	require.Equal(t, http.StatusOK, forceSubmitResponse.StatusCode)
	require.NoError(t, db.First(&extended, "id = ?", roomAParticipants[0].ID).Error)
	require.Equal(t, domain.StatusPesertaSelesai, extended.Status)
	require.NotNil(t, extended.WaktuSelesai)

	forbiddenBulk := examRequest(t, app, http.MethodPost,
		"/api/v1/ujian/"+event.ID+"/pengawas/force-submit?room_id="+roomB.ID,
		teacherTokens.AccessToken, nil)
	require.Equal(t, http.StatusForbidden, forbiddenBulk.StatusCode)

	var roomBParticipant domain.EventPeserta
	require.NoError(t, db.Where("event_id = ? AND ruang_id = ?", event.ID, roomB.ID).First(&roomBParticipant).Error)
	blockPath := fmt.Sprintf("/api/v1/ujian/%s/pengawas/peserta/%s/blokir", event.ID, roomBParticipant.ID)
	forbiddenBlock := examRequest(t, app, http.MethodPost, blockPath,
		teacherTokens.AccessToken, []byte(`{"reason":"Tidak berada di ruang pengawas"}`))
	require.Equal(t, http.StatusUnprocessableEntity, forbiddenBlock.StatusCode)
	require.NoError(t, db.First(&roomBParticipant, "id = ?", roomBParticipant.ID).Error)
	require.Equal(t, domain.StatusPesertaMengerjakan, roomBParticipant.Status)

	proctorUsecase := usecase.NewProctorUsecase(examUsecase, gormRepo.NewProctorRepository(db))
	var activeParticipant domain.EventPeserta
	require.NoError(t, db.Preload("Siswa").Where(
		"event_id = ? AND ruang_id = ? AND status = ?",
		event.ID, roomA.ID, domain.StatusPesertaMengerjakan,
	).First(&activeParticipant).Error)
	blocked, autoSubmitted, err := proctorUsecase.RecordViolation(
		context.Background(), event.ID, activeParticipant.Siswa.UserID, domain.ViolationBlur, time.Now(), 2,
	)
	require.NoError(t, err)
	require.True(t, autoSubmitted)
	require.Equal(t, domain.StatusPesertaDiblokir, blocked.Status)
	require.NotNil(t, blocked.WaktuSelesai)
}
