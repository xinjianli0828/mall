package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type OrderRevRequest struct {
	OrderID uint `json:"orderID" binding:"required"`
}

func (OrderApi) OrderRevGoodsView(c *gin.Context) {
	cr := middleware.GetBind[OrderRevRequest](c)

	claims := middleware.GetAuth(c)

	var model models.OrderModel
	err := global.DB.Take(&model, "id = ? and user_id = ?", cr.OrderID, claims.UserID).Error
	if err != nil {
		res.FailWithMsg("订单不存在", c)
		return
	}

	if model.Status != 3 {
		res.FailWithMsg("订单必须是待收货状态", c)
		return
	}
	global.DB.Model(&model).Update("status", 4)
	res.OkWithMsg("收货成功", c)

}
