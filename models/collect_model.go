package models

// CollectModel 收藏
type CollectModel struct {
	Model
	UserID     uint       `json:"userID"`
	UserModel  UserModel  `gorm:"foreignKey:UserID" json:"-"`
	GoodsID    uint       `json:"goodsID"`
	GoodsTitle string     `json:"goodsTitle"`
	GoodsModel GoodsModel `gorm:"foreignKey:GoodsID" json:"-"`
}
