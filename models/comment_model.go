package models

// CommentModel 评价
type CommentModel struct {
	Model
	UserID          uint            `json:"userID"`
	UserModel       UserModel       `gorm:"foreignKey:UserID" json:"-"`
	OrderGoodsID    uint            `json:"orderGoodsID"` // 评价的是这个人下单买的商品
	OrderGoodsModel OrderGoodsModel `gorm:"foreignKey:OrderGoodsID" json:"-"`
	Content         string          `json:"content"` // 评价内容
	Level           int8            `json:"level"`   // 满意度 1-5
}
