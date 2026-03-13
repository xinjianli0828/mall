package models

import (
	"mall/models/ctype"
)

// CouponModel 优惠券
type CouponModel struct {
	Model
	Title       string           `json:"title"`       //优惠券的名字
	Type        ctype.CouponType `json:"type"`        //优惠券的类型
	CouponPrice int              `json:"couponPrice"` // 能够优惠的金额
	Threshold   int              `json:"threshold"`   // 使用门槛  0 表示无门槛
	Validity    int              `json:"validity"`    // 有效期 从领取之日开始计算 单位小时
	Num         int              `json:"num"`         // 优惠券张数
	Receive     int              `json:"receive"`     // 领取的张数
	GoodsID     *uint            `json:"goodsID"`     // 关联的商品
	Festival    *string          `json:"festival"`    // 节日名称
}
