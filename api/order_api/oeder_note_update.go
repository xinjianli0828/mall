package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type OrderNoteUpdateRequest struct {
	OrderGoodsID uint   `json:"orderGoodsID" binding:"required"`
	Note         string `json:"note" binding:"required"`
}

func (OrderApi) OrderNoteUpdateView(c *gin.Context) {
	cr := middleware.GetBind[OrderNoteUpdateRequest](c)
	claims := middleware.GetAuth(c)

	var model models.OrderGoodsModel
	err := global.DB.Preload("OrderModel").Take(&model, "id = ? and user_id = ?", cr.OrderGoodsID, claims.UserID).Error
	if err != nil {
		res.FailWithMsg("订单商品不存在", c)
		return
	}

	if !(model.OrderModel.Status == 1 || model.OrderModel.Status == 2) {
		res.FailWithMsg("订单备注不可修改", c)
		return
	}

	global.DB.Model(&model).Update("note", cr.Note)

	res.OkWithMsg("订单商品备注修改成功", c)
}
