package models

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"time"
)

// OrderModel 订单
type OrderModel struct {
	Model
	DeletedAt      *gorm.DeletedAt    `json:"deletedAt"`
	UserID         uint               `json:"userID"`                      // 用户ID
	UserModel      UserModel          `gorm:"foreignKey:UserID" json:"-"`  // 用户
	AddrID         uint               `json:"addrID"`                      // 地址ID
	AddrModel      AddrModel          `gorm:"foreignKey:AddrID" json:"-"`  // 地址
	OrderGoodsList []OrderGoodsModel  `gorm:"foreignKey:OrderID" json:"-"` // 订单商品
	UserCouponList []OrderCouponModel `gorm:"foreignKey:OrderID" json:"-"` // 订单优惠券
	PayType        int8               `json:"payType"`                     // 支付方式
	Price          int                `json:"price"`                       // 订单的价格
	Coupon         int                `json:"coupon"`                      // 优惠的金额
	No             string             `gorm:"size:32" json:"no"`           // 订单号
	Status         int8               `json:"status"`                      // 订单状态
	PayTime        *time.Time         `json:"payTime"`                     // 支付时间
	PayUrl         string             `json:"payUrl"`                      // 支付链接
	CarIDList      []uint             `gorm:"type:longtext;serializer;json"json:"CarIDList"`
	//WaybillNumber  string             `gorm:"size:32" json:"waybillNumber"` // 物流单号

}

func (o *OrderModel) BeforeDelete(tx *gorm.DB) error {
	if tx.Statement.Unscoped {
		logrus.Infof("管理员删除订单")
		// 订单商品表
		var goodsList []OrderGoodsModel
		tx.Find(&goodsList, "order_id = ?", o.ID)
		if len(goodsList) > 0 {
			tx.Delete(&goodsList)
		}
		logrus.Infof("删除关联商品 %d 条", len(goodsList))
		// 订单优惠券表
		var couponList []OrderCouponModel
		tx.Find(&couponList, "order_id = ?", o.ID)
		if len(couponList) > 0 {
			tx.Delete(&couponList)
		}
		logrus.Infof("删除关联优惠券 %d 条", len(couponList))
	}
	return nil
}

// OrderGoodsModel 订单商品
type OrderGoodsModel struct {
	Model
	OrderID       uint       `json:"orderID"` // 订单ID
	OrderModel    OrderModel `gorm:"foreignKey:OrderID" json:"-"`
	GoodsID       uint       `json:"goodsID"` // 商品ID
	GoodsModel    GoodsModel `gorm:"foreignKey:OrderID" json:"-"`
	UserID        uint       `json:"userID"` // 用户ID
	UserModel     UserModel  `gorm:"foreignKey:UserID" json:"-"`
	Price         int        `json:"price"`                        // 商品价格
	Num           int        `json:"num"`                          // 商品数量
	Note          string     `json:"note"`                         // 备注
	WaybillNumber string     `gorm:"size:32" json:"waybillNumber"` // 运单号
	Status        int8       `json:"status"`                       // 状态 0 1 已发货
}

type OrderCouponModel struct {
	Model
	OrderID         uint            `json:"orderID"` // 订单ID
	OrderModel      OrderModel      `gorm:"foreignKey:OrderID" json:"-"`
	UserID          uint            `json:"userID"` // 用户ID
	UserModel       UserModel       `gorm:"foreignKey:UserID" json:"-"`
	UserCouponID    uint            `json:"userCouponID"` // 用户优惠券ID
	UserCouponModel UserCouponModel `gorm:"foreignKey:UserCouponID" json:"-"`
}
