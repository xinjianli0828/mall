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
	OrderGoodsID  uint   `json:"orderGoodsID" binding:"required"`
	WaybillNumber string `json:"waybillNumber"`
	Message       string `json:"message"`
}

func (OrderApi) OrderSendOutGoodsView(c *gin.Context) {
	cr := middleware.GetBind[OrderSendOutGoodsRequest](c)

	var model models.OrderGoodsModel
	err := global.DB.Preload("OrderModel").Take(&model, cr.OrderGoodsID).Error
	if err != nil {
		res.FailWithMsg("订单商品不存在", c)
		return
	}

	if model.OrderModel.Status != 2 {
		res.FailWithMsg("订单必须是待发货状态", c)
		return
	}

	err = global.DB.Transaction(func(tx *gorm.DB) error {
		//订单商品
		err = tx.Model(&model).Updates(map[string]any{
			"status":         1,
			"waybill_number": cr.WaybillNumber,
		}).Error
		if err != nil {
			return err
		}
		//查订单是不是都发完货了
		var orderGoods []models.OrderGoodsModel
		tx.Find(&orderGoods, "order_id = ? and status =0", model.OrderID)
		if len(orderGoods) == 0 {
			tx.Model(&model.OrderModel).Update("status", 3)
		}

		if cr.Message != "" {
			err = global.DB.Create(&models.MessageModel{
				UserID:       model.UserID,
				OrderID:      cr.OrderGoodsID,
				GoodsID:      model.GoodsID,
				OrderGoodsID: model.ID,
				MsgList:      []string{cr.Message},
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
