package models

import "time"

type UserCouponModel struct {
	Model
	UserID      uint        `json:"userID"`
	UserModel   UserModel   `gorm:"foreignKey:UserID" json:"-"`
	CouponID    uint        `json:"couponID"`
	CouponModel CouponModel `gorm:"foreignKey:CouponID" json:"-"`
	Status      int8        `json:"status"`  // 优惠券状态 0:未使用 1:已使用 2:已过期
	EndTime     time.Time   `json:"endTime"` //一定会有过期时间
}
