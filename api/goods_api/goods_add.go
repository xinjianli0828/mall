package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
	"time"
)

type SecKillRequest struct {
	Price     int              `json:"price"`
	StartTime *ctype.LocalTime `json:"startTime"`
	EndTime   *ctype.LocalTime `json:"endTime"`
}

type CouponRequest struct {
	CouponPrice int              `json:"couponPrice"` // 能够优惠的金额
	Threshold   int              `json:"threshold"`   // 使用门槛
	StartTime   *ctype.LocalTime `json:"startTime"`   // 开始时间
	EndTime     *ctype.LocalTime `json:"endTime"`     // 结束时间
	Num         int              `json:"num"`         // 优惠券张数
}

type GoodsAddRequest struct {
	Title           string               `json:"title" binding:"required,max=64"`
	VideoPath       *string              `json:"videoPath"`                      // 商品视频
	Images          []string             `json:"images" binding:"required"`      // 商品主图
	Price           int                  `json:"price" binding:"required,min=1"` // 价格 单位分
	Inventory       *int                 `json:"inventory"`                      // 库存 没写就是无限
	Category        string               `json:"category"`                       // 商品分类
	Abstract        string               `json:"abstract"`                       // 商品简介
	GoodsConfigList []models.GoodsConfig `json:"goodsConfigList"`                // 商品高级配置
	SecKill         bool                 `json:"secKill"`                        // 是否参与秒杀
	SecKillInfo     *SecKillRequest      `json:"secKillInfo"`                    // 秒杀信息
	Coupon          bool                 `json:"coupon"`                         // 是否开启商品优惠券
	CouponInfo      *CouponRequest       `json:"couponInfo"`                     // 优惠券信息
}

func (GoodsApi) GoodsAddView(c *gin.Context) {
	cr := middleware.GetBind[GoodsAddRequest](c)

	//主图只有9张
	if len(cr.Images) > 9 {
		res.FailWithMsg("商品图不能超过9张", c)
		return
	}

	//名称不能重复
	var model models.GoodsModel
	err := global.DB.Take(&model, "title = ?", cr.Title).Error
	if err == nil {
		res.FailWithMsg("商品名称重复", c)
		return
	}
	//是否参加秒杀
	if cr.SecKill {
		if cr.SecKillInfo == nil {
			res.FailWithMsg("秒杀信息不能为空", c)
			return
		}
		if cr.SecKillInfo.Price <= 0 {
			res.FailWithMsg("秒杀价格不能小于等于0", c)
			return
		}
		if cr.SecKillInfo.Price >= cr.Price {
			res.FailWithMsg("秒杀价格不能大于等于商品价格", c)
			return
		}
		if cr.SecKillInfo.StartTime == nil || cr.SecKillInfo.EndTime == nil {
			res.FailWithMsg("秒杀时间不能为空", c)
			return
		}

		sub := time.Time(*cr.SecKillInfo.EndTime).Sub(time.Time(*cr.SecKillInfo.StartTime))
		if sub.Seconds() <= 0 {
			res.FailWithMsg("秒杀结束时间不能小于开始时间", c)
			return
		}

		now := time.Now()
		sub = time.Time(*cr.SecKillInfo.EndTime).Sub(now)
		if sub.Seconds() <= 0 {
			res.FailWithMsg("秒杀结束时间不能小于当前时间", c)
			return
		}

	}

	//是否参加优惠券
	if cr.Coupon {
		if cr.CouponInfo == nil {
			res.FailWithMsg("优惠券信息不能为空", c)
			return
		}
		if cr.CouponInfo.CouponPrice <= 0 {
			res.FailWithMsg("优惠券价格不能小于等于0", c)
			return
		}
		if cr.CouponInfo.Num <= 0 {
			res.FailWithMsg("优惠券张数不能小于等于0", c)
			return
		}

	}

	model = models.GoodsModel{
		Title:           cr.Title,
		VideoPath:       cr.VideoPath,
		Images:          cr.Images,
		Price:           cr.Price,
		Inventory:       cr.Inventory,
		Category:        cr.Category,
		Abstract:        cr.Abstract,
		GoodsConfigList: cr.GoodsConfigList,
		SecKill:         cr.SecKill,
		Coupon:          cr.Coupon,
	}
	//添加商品
	err = global.DB.Create(&model).Error
	if err != nil {
		res.FailWithMsg("商品添加失败", c)
		return
	}

	//判断是否需要将商品添加到秒杀里面
	if cr.SecKill {
		global.DB.Create(&models.SecKillModel{
			GoodsID:   model.ID,
			KillPrice: cr.SecKillInfo.Price,
			StartTime: time.Time(*cr.SecKillInfo.StartTime),
			EndTime:   time.Time(*cr.SecKillInfo.EndTime),
		})
	}

	//判断是否需要将商品添加到优惠券里面
	if cr.Coupon {
		co := models.CouponModel{
			Title:       "商品优惠券",
			Type:        ctype.CouponGoodsType,
			CouponPrice: cr.CouponInfo.CouponPrice,
			Threshold:   cr.CouponInfo.Threshold,
			Num:         cr.CouponInfo.Num,
			GoodsID:     &model.ID,
		}
		if cr.CouponInfo.StartTime != nil {
			startTime := time.Time(*cr.CouponInfo.StartTime)
			co.StartTime = &startTime
		}
		if cr.CouponInfo.EndTime != nil {
			endTime := time.Time(*cr.CouponInfo.EndTime)
			co.EndTime = &endTime
		}
		global.DB.Create(&co)

	}
	res.Ok(model.ID, "商品添加成功", c)
	return
}
