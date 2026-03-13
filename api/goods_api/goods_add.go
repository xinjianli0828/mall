package goods_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

type GoodsAddRequest struct {
	Title           string               `json:"title" binding:"required,max=64"`
	VideoPath       *string              `json:"videoPath"`                      // 商品视频
	Images          []string             `json:"images" binding:"required"`      // 商品主图
	Price           int                  `json:"price" binding:"required,min=1"` // 价格 单位分
	Inventory       *int                 `json:"inventory"`                      // 库存 没写就是无限
	Category        string               `json:"category"`                       // 商品分类
	Abstract        string               `json:"abstract"`                       // 商品简介
	GoodsConfigList []models.GoodsConfig `json:"goodsConfigList"`                // 商品高级配置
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

	model = models.GoodsModel{
		Title:           cr.Title,
		VideoPath:       cr.VideoPath,
		Images:          cr.Images,
		Price:           cr.Price,
		Inventory:       cr.Inventory,
		Category:        cr.Category,
		Abstract:        cr.Abstract,
		GoodsConfigList: cr.GoodsConfigList,
		Status:          ctype.GoodsStatusTop,
	}
	//添加商品
	err = global.DB.Create(&model).Error
	if err != nil {
		res.FailWithMsg("商品添加失败", c)
		return
	}

	// 判断是否有新商品优惠券
	var couponList []models.CouponModel
	global.DB.Find(&couponList, "`type` = ?", ctype.CouponNewGoodsType)
	if len(couponList) > 0 {
		// 创建对应的商品优惠券
		var addGoodsCouponList []models.CouponModel
		for _, couponModel := range couponList {
			couponModel.Model = models.Model{}
			couponModel.Type = ctype.CouponGoodsType
			couponModel.GoodsID = &model.ID
			couponModel.Title = fmt.Sprintf("%s商品优惠券", model.Title)
			addGoodsCouponList = append(addGoodsCouponList, couponModel)
		}
		global.DB.Create(&addGoodsCouponList)
		logrus.Infof("添加商品优惠券 %d", len(addGoodsCouponList))
	}

	res.Ok(model.ID, "商品添加成功", c)
	return
}
