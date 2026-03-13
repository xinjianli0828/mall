package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

type GoodsStatusUpdateRequest struct {
	ID     uint                  `json:"id"`
	Status ctype.GoodsStatusType `json:"status"`
}

func (GoodsApi) GoodsStatusUpdateView(c *gin.Context) {
	cr := middleware.GetBind[GoodsStatusUpdateRequest](c)

	var model models.GoodsModel
	err := global.DB.Take(&model, cr.ID).Error
	if err != nil {
		res.FailWithMsg("商品不存在", c)
		return
	}

	global.DB.Model(&model).Update("status", cr.Status)
	// 如果商品在购物车里面，此时商品下架了，怎么办？ -> 购物车商品失效（变为灰色，不能下单）
	// 如果商品在用户订单里面，此时商品下架了，怎么办？ -> 订单失效（变为灰色，不能支付）
	res.OkWithMsg("商品状态更新成功", c)
}
