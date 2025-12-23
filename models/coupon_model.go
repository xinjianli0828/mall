package models

import (
	"mall/models/ctype"
	"time"
)

// CouponModel 优惠券
type CouponModel struct {
	Model
	Title        string           `json:"title"`        //优惠券的名字
	Type         ctype.CouponType `json:"type"`         //优惠券的类型
	CouponPrice  int              `json:"couponPrice"`  // 能够优惠的金额
	Threshold    int              `json:"threshold"`    // 使用门槛  0 表示无门槛
	StartTime    *time.Time       `json:"startTime"`    // 开始时间
	EndTime      *time.Time       `json:"endTime"`      // 结束时间
	Num          int              `json:"num"`          // 优惠券张数
	Receive      int              `json:"receive"`      // 领取的张数
	Push         int8             `json:"push"`         // 推广方式
	GoodsID      *uint            `json:"goodsID"`      // 关联的商品
	GoodCategory *string          `json:"goodCategory"` // 关联商品的门类
}
