package models

type UserLoginModel struct {
	Model
	UserID uint   `json:"userID"`
	Ip     string `gorm:"size32"  json:"ip"`
	Addr   string `gorm:"size64"  json:"addr"`
	Ua     string `gorm:"size128" json:"ua"`
}
