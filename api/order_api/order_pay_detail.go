package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type OrderPayDetailRequest struct {
	No string `form:"no" binding:"required"`
}
type OrderPayDetailResponse struct {
	No    string `json:"no"`
	Price int    `json:"price"`
}

func (OrderApi) OrderPayDetailView(c *gin.Context) {
	cr := middleware.GetBind[OrderPayDetailRequest](c)

	var order models.OrderModel
	err := global.DB.Take(&order, "no = ?", cr.No).Error
	if err != nil {
		res.FailWithMsg("订单不存在", c)
		return
	}

	if order.Status != 1 {
		res.FailWithMsg("订单状态不是待支付", c)
		return
	}

	data := OrderPayDetailResponse{
		No:    cr.No,
		Price: order.Price,
	}
	res.OkWithData(data, c)

}
