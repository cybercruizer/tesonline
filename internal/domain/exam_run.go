package domain

import "time"

type TipeViolation string

const (
	ViolationTabLeave  TipeViolation = "tab_leave"
	ViolationTabReturn TipeViolation = "tab_return"
	ViolationBlur      TipeViolation = "blur"
	ViolationFocus     TipeViolation = "focus"
	ViolationBlocked   TipeViolation = "blocked"
	ViolationUnblocked TipeViolation = "unblocked"
)

type JawabanSiswa struct {
	Base
	EventPesertaID string        `gorm:"type:varchar(36);not null;uniqueIndex:idx_peserta_soal" json:"event_peserta_id"`
	EventPeserta   *EventPeserta `gorm:"foreignKey:EventPesertaID" json:"event_peserta,omitempty"`
	SoalID         string        `gorm:"type:varchar(36);not null;uniqueIndex:idx_peserta_soal" json:"soal_id"`
	Soal           *Soal         `gorm:"foreignKey:SoalID" json:"soal,omitempty"`
	Jawaban        string        `gorm:"type:text" json:"jawaban"`
	IsCorrect      *bool         `json:"is_correct,omitempty"`
	Poin           float64       `gorm:"type:decimal(5,2);default:0" json:"poin"`
	AnsweredAt     time.Time     `json:"answered_at"`
}

type PesertaSoal struct {
	Base
	EventPesertaID string        `gorm:"type:varchar(36);not null;uniqueIndex:idx_peserta_soal_order;uniqueIndex:idx_peserta_soal_id" json:"event_peserta_id"`
	SoalID         string        `gorm:"type:varchar(36);not null;uniqueIndex:idx_peserta_soal_id;index" json:"soal_id"`
	Urutan         int           `gorm:"not null;uniqueIndex:idx_peserta_soal_order" json:"urutan"`
	UrutanOpsi     string        `gorm:"type:text" json:"-"`
	Soal           *Soal         `gorm:"foreignKey:SoalID" json:"soal,omitempty"`
	EventPeserta   *EventPeserta `gorm:"foreignKey:EventPesertaID" json:"-"`
}

type ViolationLog struct {
	Base
	EventPesertaID string        `gorm:"type:varchar(36);not null;index" json:"event_peserta_id"`
	EventPeserta   *EventPeserta `gorm:"foreignKey:EventPesertaID" json:"event_peserta,omitempty"`
	Tipe           TipeViolation `gorm:"type:varchar(30);not null" json:"tipe"`
	Waktu          time.Time     `gorm:"not null" json:"waktu"`
	DurasiDetik    int           `gorm:"type:int;default:0" json:"durasi_detik"`
	Keterangan     string        `gorm:"type:varchar(255)" json:"keterangan,omitempty"`
}
