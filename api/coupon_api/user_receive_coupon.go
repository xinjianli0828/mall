package coupon_api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
	"sync"
	"time"
)

type UserReceiveCouponRequest struct {
	CouponID uint `json:"couponID" binding:"required" `
}

var mutex sync.Mutex

func (CouponApi) UserReceiveCouponView(c *gin.Context) {
	cr := middleware.GetBind[UserReceiveCouponRequest](c)

	user, err := middleware.GetUser(c)
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}

	var coupon models.CouponModel
	err = global.DB.Take(&coupon, cr.CouponID).Error
	if err != nil {
		res.FailWithMsg("优惠券不存在", c)
		return
	}

	// 通过加锁解决并发问题
	mutex.Lock()
	defer mutex.Unlock()

	if coupon.Receive == coupon.Num {
		res.FailWithMsg("优惠券已经领完啦！", c)
		return
	}
	var userCoupon models.UserCouponModel
	err = global.DB.Take(&userCoupon, "user_id = ? and coupon_id = ?", user.ID, cr.CouponID).Error
	if err == nil {
		res.FailWithMsg("你已经领取过该优惠券啦", c)
		return
	}

	// 原子性
	err = global.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Create(&models.UserCouponModel{
			UserID:   user.ID,
			CouponID: cr.CouponID,
			Status:   ctype.CouponStatusNotUsed,
			EndTime:  time.Now().Add(time.Duration(coupon.Validity) * time.Hour),
		}).Error
		if err != nil {
			return err
		}
		// 增加领取数
		err = tx.Model(&coupon).Update("receive", gorm.Expr("receive + 1")).Error
		return err
	})
	if err != nil {
		res.FailWithMsg("领取优惠券失败", c)
		return
	}
	res.OkWithMsg("优惠券领取成功", c)
}
