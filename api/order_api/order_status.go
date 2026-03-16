package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type OrderStatusRequest struct {
	No string `form:"no" binding:"required"`
}

type OrderStatusResponse struct {
	Status int8 `json:"status"`
}

func (OrderApi) OrderStatusView(c *gin.Context) {
	cr := middleware.GetBind[OrderStatusRequest](c)
	claims := middleware.GetAuth(c)

	var model models.OrderModel
	err := global.DB.Take(&model, "user_id = ? and no = ?", claims.UserID, cr.No).Error
	if err != nil {
		res.FailWithMsg("订单不存在", c)
		return
	}

	res.OkWithData(OrderStatusResponse{
		Status: model.Status,
	}, c)

}
