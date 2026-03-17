package data_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type StatisticsUserResponse struct {
	CarNum          int64 `json:"carNum"`
	MsgNum          int64 `json:"msgNum"`
	Obligation      int   `json:"obligation"`      // 待付款
	PendingShipment int   `json:"pendingShipment"` // 待发货
	PendingPut      int   `json:"pendingPut"`      // 待收货
	PendingComment  int   `json:"pendingComment"`  // 待评价
}

func (DataApi) StatisticsUserView(c *gin.Context) {
	claims := middleware.GetAuth(c)
	var data StatisticsUserResponse

	global.DB.Model(models.CarModel{}).Where("user_id = ?", claims.UserID).Count(&data.CarNum)
	global.DB.Model(models.MessageModel{}).Where("user_id = ? and is_read = 0", claims.UserID).Count(&data.MsgNum)

	var orderList []models.OrderModel
	global.DB.Find(&orderList, "user_id = ?", claims.UserID)
	for _, model := range orderList {
		switch model.Status {
		case 1:
			data.Obligation++
		case 2:
			data.PendingShipment++
		case 3:
			data.PendingPut++
		case 4:
			data.PendingComment++
		}
	}
	res.OkWithData(data, c)

}
