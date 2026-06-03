package models

type UserJabatan struct {
	IDUserJabatan uint `gorm:"primaryKey;column:id_user_jabatan" json:"id_user_jabatan"`
	UserID        uint `gorm:"column:id_user" json:"id_user"`
	JabatanID     uint `gorm:"column:id_jabatan" json:"id_jabatan"`
	IsPrimary     bool `gorm:"column:is_primary" json:"is_primary"`

	Jabatan *Jabatan `gorm:"foreignKey:JabatanID;references:IDJabatan" json:"jabatan,omitempty"`
}

func (UserJabatan) TableName() string {
	return "user_jabatan"
}
