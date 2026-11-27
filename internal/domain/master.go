package domain

type Jurusan struct {
	Base
	Kode      string   `gorm:"type:varchar(50);uniqueIndex;not null" json:"kode"`
	Nama      string   `gorm:"type:varchar(150);not null" json:"nama"`
	Deskripsi string   `gorm:"type:text" json:"deskripsi,omitempty"`
	Kelas     []Kelas  `gorm:"foreignKey:JurusanID;constraint:OnDelete:CASCADE;" json:"kelas,omitempty"`
	Mapels    []*Mapel `gorm:"many2many:mapel_jurusans;joinForeignKey:jurusan_id;joinReferences:mapel_id;" json:"mapels,omitempty"`
}

type Kelas struct {
	Base
	Nama      string   `gorm:"type:varchar(100);not null" json:"nama"`
	Tingkat   int      `gorm:"type:int;not null" json:"tingkat"`
	JurusanID string   `gorm:"type:varchar(36);not null;index" json:"jurusan_id"`
	Jurusan   *Jurusan `gorm:"foreignKey:JurusanID" json:"jurusan,omitempty"`
	Kapasitas int      `gorm:"type:int;default:36" json:"kapasitas"`
}

type Mapel struct {
	Base
	Kode     string         `gorm:"type:varchar(50);uniqueIndex;not null" json:"kode"`
	Nama     string         `gorm:"type:varchar(150);not null" json:"nama"`
	Kelompok string         `gorm:"type:varchar(50)" json:"kelompok,omitempty"`
	Jurusans []*Jurusan     `gorm:"many2many:mapel_jurusans;joinForeignKey:mapel_id;joinReferences:jurusan_id;" json:"jurusans,omitempty"`
	Gurus    []*GuruProfile `gorm:"many2many:guru_mapels;joinForeignKey:mapel_id;joinReferences:guru_profile_id;" json:"gurus,omitempty"`
}

type RuangUjian struct {
	Base
	Nama      string `gorm:"type:varchar(100);not null;uniqueIndex" json:"nama"`
	Lokasi    string `gorm:"type:varchar(150)" json:"lokasi,omitempty"`
	Kapasitas int    `gorm:"type:int;default:40" json:"kapasitas"`
	IsActive  bool   `gorm:"default:true;not null" json:"is_active"`
}
