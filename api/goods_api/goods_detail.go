package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/jwts"
	"mall/utils/res"
)

type GoodsDetailCoupon struct {
	CouponID    uint `json:"couponId"`    // 优惠券id
	CouponPrice int  `json:"couponPrice"` // 能够优惠的金额
	Threshold   int  `json:"threshold"`   // 使用门槛
	IsReceive   bool `json:"isReceive"`   // 是否领取
}

type GoodsDetailResponse struct {
	models.GoodsModel
	IsCollect         bool               `json:"isCollect"`
	IsGoodCoupon      bool               `json:"isGoodCoupon"`
	GoodsDetailCoupon *GoodsDetailCoupon `json:"goodsDetailCoupon"`
}

func (GoodsApi) GoodsDetailView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	var model models.GoodsModel
	err := global.DB.Take(&model, cr.ID).Error
	if err != nil {
		res.FailWithMsg("商品不存在", c)
		return
	}

	data := GoodsDetailResponse{
		GoodsModel: model,
	}

	// 判断用户是否登录
	token := c.GetHeader("token")
	claims, err := jwts.CheckToken(token)

	// 查这个商品是否有商品优惠券
	// 查这个商品是否有商品优惠券
	var coupon models.CouponModel
	err = global.DB.Take(&coupon, "`type` = ? and goods_id = ?", ctype.CouponGoodsType, cr.ID).Error
	if err == nil {
		// 有商品优惠券
		data.GoodsDetailCoupon = &GoodsDetailCoupon{
			CouponID:    coupon.ID,
			CouponPrice: coupon.CouponPrice,
			Threshold:   coupon.Threshold,
		}
		if claims != nil {
			var userCoupon models.UserCouponModel
			err = global.DB.Take(&userCoupon, "user_id = ? and coupon_id = ?", claims.UserID, coupon.ID).Error
			if err == nil {
				data.GoodsDetailCoupon.IsReceive = true
			}
		}
	}

	if claims != nil {
		// 用户登录
		var userCollect models.CollectModel
		err = global.DB.Take(&userCollect, "user_id = ? and goods_id = ?", claims.UserID, model.ID).Error
		if err == nil {
			data.IsCollect = true
		}
	}

	res.OkWithData(data, c)
}
