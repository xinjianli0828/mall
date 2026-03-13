package coupon_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

type CouponCreateRequest struct {
	Title       string           `json:"title"`
	Type        ctype.CouponType `json:"type" binding:"required"`
	CouponPrice int              `json:"couponPrice" binding:"required"` // 能够优惠的金额
	Threshold   int              `json:"threshold"`                      // 使用门槛
	Validity    int              `json:"validity" binding:"required"`    // 时效，领取之日开始算 单位小时
	Num         int              `json:"num" binding:"required"`         // 优惠券张数
	GoodsID     *uint            `json:"goodsID"`                        // 关联的商品
	Festival    *string          `json:"festival"`                       // 节日名称
}

func (CouponApi) CouponCreateView(c *gin.Context) {

	cr := middleware.GetBind[CouponCreateRequest](c)

	switch cr.Type {
	case ctype.CouponFestivalType:
		if cr.Festival == nil || *cr.Festival == "" {
			res.FailWithMsg("节日优惠券必须输入节日名称", c)
			return
		}
	case ctype.CouponGoodsType:
		if cr.GoodsID == nil || *cr.GoodsID == 0 {
			res.FailWithMsg("商品优惠券必须选择商品", c)
			return
		}
	}

	err := global.DB.Create(&models.CouponModel{
		Title:       cr.Title,
		Type:        cr.Type,
		CouponPrice: cr.CouponPrice,
		Threshold:   cr.Threshold,
		Validity:    cr.Validity,
		Num:         cr.Num,
		GoodsID:     cr.GoodsID,
		Festival:    cr.Festival,
	}).Error
	if err != nil {
		res.FailWithMsg("优惠券创建失败", c)
		return
	}

	res.OkWithMsg("优惠券创建成功", c)

}
