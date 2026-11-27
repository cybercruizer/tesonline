package domain

import "time"

type StatusUjian string

const (
	StatusUjianDraft     StatusUjian = "draft"
	StatusUjianScheduled StatusUjian = "scheduled"
	StatusUjianActive    StatusUjian = "active"
	StatusUjianCompleted StatusUjian = "completed"
	StatusUjianGraded    StatusUjian = "graded"
)

type StatusPeserta string

const (
	StatusPesertaBelumMulai  StatusPeserta = "belum_mulai"
	StatusPesertaMengerjakan StatusPeserta = "mengerjakan"
	StatusPesertaSelesai     StatusPeserta = "selesai"
	StatusPesertaDiblokir    StatusPeserta = "diblokir"
)

type EventUjian struct {
	Base
	Nama               string          `gorm:"type:varchar(150);not null" json:"nama"`
	MapelID            string          `gorm:"type:varchar(36);not null;index" json:"mapel_id"`
	Mapel              *Mapel          `gorm:"foreignKey:MapelID" json:"mapel,omitempty"`
	BankSoalID         string          `gorm:"type:varchar(36);not null;index" json:"bank_soal_id"`
	BankSoal           *BankSoal       `gorm:"foreignKey:BankSoalID" json:"bank_soal,omitempty"`
	JumlahSoal         int             `gorm:"type:int;not null" json:"jumlah_soal"`
	DurasiMenit        int             `gorm:"type:int;not null" json:"durasi_menit"`
	JadwalMulai        time.Time       `gorm:"not null" json:"jadwal_mulai"`
	JadwalSelesai      time.Time       `gorm:"not null" json:"jadwal_selesai"`
	AcakSoal           bool            `gorm:"default:true;not null" json:"acak_soal"`
	AcakOpsi           bool            `gorm:"default:true;not null" json:"acak_opsi"`
	TampilkanHasil     bool            `gorm:"default:false;not null" json:"tampilkan_hasil"`
	NavigasiSoal       bool            `gorm:"default:true;not null" json:"navigasi_soal"`
	ToleransiTabSwitch int             `gorm:"type:int;default:3;not null" json:"toleransi_tab_switch"`
	Status             StatusUjian     `gorm:"type:varchar(20);default:'draft';not null;index" json:"status"`
	CreatedBy          string          `gorm:"type:varchar(36);not null;index" json:"created_by"`
	Pesertas           []EventPeserta  `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE;" json:"pesertas,omitempty"`
	Pengawas           []EventPengawas `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE;" json:"pengawas,omitempty"`
	Kelas              []EventKelas    `gorm:"foreignKey:EventID;constraint:OnDelete:CASCADE;" json:"kelas,omitempty"`
}

type EventPeserta struct {
	Base
	EventID            string         `gorm:"type:varchar(36);not null;uniqueIndex:idx_event_siswa" json:"event_id"`
	Event              *EventUjian    `gorm:"foreignKey:EventID" json:"event,omitempty"`
	SiswaID            string         `gorm:"type:varchar(36);not null;uniqueIndex:idx_event_siswa" json:"siswa_id"`
	Siswa              *SiswaProfile  `gorm:"foreignKey:SiswaID" json:"siswa,omitempty"`
	RuangID            *string        `gorm:"type:varchar(36);index" json:"ruang_id,omitempty"`
	Ruang              *RuangUjian    `gorm:"foreignKey:RuangID" json:"ruang,omitempty"`
	Status             StatusPeserta  `gorm:"type:varchar(20);default:'belum_mulai';not null;index" json:"status"`
	WaktuMulai         *time.Time     `json:"waktu_mulai,omitempty"`
	WaktuSelesai       *time.Time     `json:"waktu_selesai,omitempty"`
	TambahanWaktuDetik int            `gorm:"type:int;default:0;not null" json:"tambahan_waktu_detik"`
	Online             bool           `gorm:"-" json:"online"`
	Skor               float64        `gorm:"type:decimal(5,2);default:0" json:"skor"`
	TotalViolations    int            `gorm:"type:int;default:0" json:"total_violations"`
	Soal               []PesertaSoal  `gorm:"foreignKey:EventPesertaID;constraint:OnDelete:CASCADE;" json:"-"`
	Jawaban            []JawabanSiswa `gorm:"foreignKey:EventPesertaID;constraint:OnDelete:CASCADE;" json:"jawaban,omitempty"`
}

type EventPengawas struct {
	EventID string       `gorm:"type:varchar(36);primaryKey" json:"event_id"`
	GuruID  string       `gorm:"type:varchar(36);primaryKey" json:"guru_id"`
	Guru    *GuruProfile `gorm:"foreignKey:GuruID" json:"guru,omitempty"`
	RuangID *string      `gorm:"type:varchar(36);index" json:"ruang_id,omitempty"`
	Ruang   *RuangUjian  `gorm:"foreignKey:RuangID" json:"ruang,omitempty"`
}

type EventKelas struct {
	EventID string  `gorm:"type:varchar(36);primaryKey" json:"event_id"`
	KelasID string  `gorm:"type:varchar(36);primaryKey" json:"kelas_id"`
	RuangID *string `gorm:"type:varchar(36);index" json:"ruang_id,omitempty"`
	Kelas   *Kelas  `gorm:"foreignKey:KelasID" json:"kelas,omitempty"`
}
