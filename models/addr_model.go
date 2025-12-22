package models

// AddrModel 地址
type AddrModel struct {
	Model
	UserID     uint      `json:"user_id"`
	UserModel  UserModel `gorm:"foreignKey:UserID" json:"-"`
	Name       string    `gorm:"size:16" json:"name"`       //姓名
	Tel        string    `gorm:"size:16" json:"tel"`        //电话
	Addr       string    `gorm:"size:32" json:"addr"`       //大的地址
	DetailAddr string    `gorm:"size:64" json:"detailAddr"` //详细地址
	IsDefault  bool      `json:"isDefault"`                 //是否默认
}
