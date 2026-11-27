package domain

type Role string

const (
	RoleAdmin Role = "admin"
	RoleGuru  Role = "guru"
	RoleSiswa Role = "siswa"
)

type User struct {
	Base
	Username     string        `gorm:"type:varchar(100);uniqueIndex;not null" json:"username"`
	PasswordHash string        `gorm:"type:varchar(255);not null" json:"-"`
	NamaLengkap  string        `gorm:"type:varchar(150);not null" json:"nama_lengkap"`
	Role         Role          `gorm:"type:varchar(20);not null;index" json:"role"`
	FotoURL      string        `gorm:"type:varchar(255)" json:"foto_url,omitempty"`
	IsActive     bool          `gorm:"default:true;not null" json:"is_active"`
	GuruProfile  *GuruProfile  `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"guru_profile,omitempty"`
	SiswaProfile *SiswaProfile `gorm:"foreignKey:UserID;constraint:OnUpdate:CASCADE,OnDelete:CASCADE;" json:"siswa_profile,omitempty"`
}

type GuruProfile struct {
	Base
	UserID string   `gorm:"type:varchar(36);not null;uniqueIndex" json:"user_id"`
	User   *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NIP    string   `gorm:"type:varchar(50);uniqueIndex" json:"nip"`
	Mapels []*Mapel `gorm:"many2many:guru_mapels;joinForeignKey:guru_profile_id;joinReferences:mapel_id;" json:"mapels,omitempty"`
}

type SiswaProfile struct {
	Base
	UserID    string   `gorm:"type:varchar(36);not null;uniqueIndex" json:"user_id"`
	User      *User    `gorm:"foreignKey:UserID" json:"user,omitempty"`
	NIS       string   `gorm:"type:varchar(50);uniqueIndex" json:"nis"`
	KelasID   *string  `gorm:"type:varchar(36);index" json:"kelas_id,omitempty"`
	Kelas     *Kelas   `gorm:"foreignKey:KelasID" json:"kelas,omitempty"`
	JurusanID *string  `gorm:"type:varchar(36);index" json:"jurusan_id,omitempty"`
	Jurusan   *Jurusan `gorm:"foreignKey:JurusanID" json:"jurusan,omitempty"`
}
