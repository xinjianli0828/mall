package models

// CarModel 购物车
type CarModel struct {
	Model
	UserID     uint       `json:"userID"` //用户ID
	UserModel  UserModel  `gorm:"foreignKey:UserID" json:"-"`
	GoodsID    uint       `json:"goodsID"` //商品ID
	GoodsModel GoodsModel `gorm:"foreignKey:GoodsID" json:"-"`
	Price      int        `json:"price"` //价格
	Num        int        `json:"num"`   //数量
}
