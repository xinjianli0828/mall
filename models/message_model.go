package models

type MessageModel struct {
	Model
	UserID          uint            `json:"userID"`
	UserModel       UserModel       `gorm:"foreignKey:UserID" json:"-"`
	OrderGoodsID    uint            `json:"orderGoodsID"` // 评价的是这个人下单买的商品
	OrderGoodsModel OrderGoodsModel `gorm:"foreignKey:OrderGoodsID" json:"-"`
	MsgList         []string        `gorm:"type:longtext;serializer:json" json:"msgList"`
	IsRead          bool            `json:"isRead"` // 是否读取
}
