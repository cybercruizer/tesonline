package domain

type TipeSoal string

const (
	TipeSoalPG          TipeSoal = "pg"
	TipeSoalPGKompleks  TipeSoal = "pg_kompleks"
	TipeSoalIsian       TipeSoal = "isian"
	TipeSoalEssay       TipeSoal = "essay"
	TipeSoalBenarSalah  TipeSoal = "benar_salah"
)

type TingkatKesulitan string

const (
	KesulitanMudah  TingkatKesulitan = "mudah"
	KesulitanSedang TingkatKesulitan = "sedang"
	KesulitanSulit  TingkatKesulitan = "sulit"
)

type BankSoal struct {
	Base
	MapelID   string `gorm:"type:varchar(36);not null;index" json:"mapel_id"`
	Mapel     *Mapel `gorm:"foreignKey:MapelID" json:"mapel,omitempty"`
	Nama      string `gorm:"type:varchar(150);not null" json:"nama"`
	Deskripsi string `gorm:"type:text" json:"deskripsi,omitempty"`
	CreatedBy string `gorm:"type:varchar(36);not null;index" json:"created_by"`
	Soals     []Soal `gorm:"foreignKey:BankSoalID;constraint:OnDelete:CASCADE;" json:"soals,omitempty"`
}

type Soal struct {
	Base
	BankSoalID       string           `gorm:"type:varchar(36);not null;index" json:"bank_soal_id"`
	Tipe             TipeSoal         `gorm:"type:varchar(30);not null" json:"tipe"`
	Konten           string           `gorm:"type:text;not null" json:"konten"`
	TingkatKesulitan TingkatKesulitan `gorm:"type:varchar(20);default:'sedang'" json:"tingkat_kesulitan"`
	BobotPoin        int              `gorm:"type:int;default:10" json:"bobot_poin"`
	Tags             string           `gorm:"type:varchar(255)" json:"tags,omitempty"`
	MediaURL         string           `gorm:"type:varchar(255)" json:"media_url,omitempty"`
	Opsi             []OpsiJawaban    `gorm:"foreignKey:SoalID;constraint:OnDelete:CASCADE;" json:"opsi,omitempty"`
}

type OpsiJawaban struct {
	Base
	SoalID    string `gorm:"type:varchar(36);not null;index" json:"soal_id"`
	Konten    string `gorm:"type:text;not null" json:"konten"`
	IsCorrect bool   `gorm:"default:false;not null" json:"is_correct"`
	Urutan    int    `gorm:"type:int;default:0" json:"urutan"`
}
