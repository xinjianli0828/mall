package order_api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type OrderSendOutGoodsRequest struct {
	OrderID       uint   `json:"orderID" binding:"required"`
	WaybillNumber string `json:"waybillNumber"`
	Message       string `json:"message"`
}

func (OrderApi) OrderSendOutGoodsView(c *gin.Context) {
	cr := middleware.GetBind[OrderSendOutGoodsRequest](c)

	var model models.OrderModel
	err := global.DB.Take(&model, cr.OrderID).Error
	if err != nil {
		res.FailWithMsg("订单不存在", c)
		return
	}

	if model.Status != 2 {
		res.FailWithMsg("订单必须是待发货状态", c)
		return
	}

	err = global.DB.Transaction(func(tx *gorm.DB) error {
		err = global.DB.Model(&model).Updates(map[string]any{
			"status":         3,
			"waybill_number": cr.WaybillNumber,
		}).Error
		if err != nil {
			return err
		}

		if cr.Message != "" {
			err = global.DB.Create(&models.MessageModel{
				UserID:  model.UserID,
				OrderID: cr.OrderID,
				MsgList: []string{cr.Message},
			}).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		res.FailWithMsg("发货失败", c)
		return
	}
	res.OkWithMsg("发货成功", c)

}
