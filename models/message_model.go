package models

import "gorm.io/gorm"

type MessageModel struct {
	Model
	DeletedAt    *gorm.DeletedAt `json:"deletedAt"`
	UserID       uint            `json:"userID"`
	UserModel    UserModel       `gorm:"foreignKey:UserID" json:"-"`
	OrderID      uint            `json:"orderID"` // 评价的是这个人下单买的商品
	OrderModel   OrderModel      `gorm:"foreignKey:OrderID" json:"-"`
	GoodsID      uint            `json:"goodsID"`
	GoodsModel   GoodsModel      `gorm:"foreignKey:GoodsID" json:"-"`
	OrderGoodsID uint            `json:"orderGoodsID"`
	MsgList      []string        `gorm:"type:longtext;serializer:json" json:"msgList"`
	IsRead       bool            `json:"isRead"` // 是否读取
}
