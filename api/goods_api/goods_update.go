package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type GoodsUpdateRequest struct {
	ID              uint                 `json:"id" binding:"required"`
	Title           string               `json:"title" binding:"required,max=64"`
	VideoPath       *string              `json:"videoPath"`                      // 商品视频
	Images          []string             `json:"images" binding:"required"`      // 商品主图
	Price           int                  `json:"price" binding:"required,min=1"` // 价格 单位分
	Inventory       *int                 `json:"inventory"`                      // 库存 没写就是无限
	Category        string               `json:"category"`                       // 商品分类
	Abstract        string               `json:"abstract"`                       // 商品简介
	GoodsConfigList []models.GoodsConfig `json:"goodsConfigList"`                // 商品高级配置
}

func (GoodsApi) GoodsUpdateView(c *gin.Context) {
	cr := middleware.GetBind[GoodsUpdateRequest](c)
	// 主图只能九张
	if len(cr.Images) > 9 {
		res.FailWithMsg("商品主图不能大于九张", c)
		return
	}

	var model models.GoodsModel
	err := global.DB.Take(&model, cr.ID).Error
	if err != nil {
		res.FailWithMsg("商品不存在", c)
		return
	}

	model.Title = cr.Title
	model.VideoPath = cr.VideoPath
	model.Images = cr.Images
	model.Price = cr.Price
	model.Inventory = cr.Inventory
	model.Category = cr.Category
	model.Abstract = cr.Abstract
	model.GoodsConfigList = cr.GoodsConfigList

	err = global.DB.Save(&model).Error
	if err != nil {
		res.FailWithMsg("商品更新失败", c)
		return
	}

	res.Ok(model.ID, "商品更新成功", c)
}
