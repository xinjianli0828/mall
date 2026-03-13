package models

type LookGoodsModel struct {
	Model
	UserID     uint       `json:"userID"`
	UserModel  UserModel  `gorm:"foreignKey:UserID" json:"-"`
	GoodsID    uint       `json:"goodsID"`
	GoodsTitle string     `json:"goodsTitle"` //缓存商品名称，做模糊匹配
	GoodsModel GoodsModel `gorm:"foreignKey:GoodsID" json:"-"`
}
