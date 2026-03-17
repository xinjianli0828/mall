package data_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

type StatisticsSystemResponse struct {
	UserNum         int64 `json:"userNum"`
	GoodsNum        int64 `json:"goodsNum"`
	SecKillNum      int64 `json:"secKillNum"`
	SuccessOrderNum int64 `json:"successOrderNum"`
	NewLoginCount   int64 `json:"newLoginCount"`
	Obligation      int   `json:"obligation"`      // 待付款
	PendingShipment int   `json:"pendingShipment"` // 待发货
	PendingPut      int   `json:"pendingPut"`      // 待收货
	PendingComment  int   `json:"pendingComment"`  // 待评价
}

func (DataApi) StatisticsSystemView(c *gin.Context) {
	var data StatisticsSystemResponse
	global.DB.Model(models.UserModel{}).Count(&data.UserNum)
	global.DB.Model(models.GoodsModel{}).Where("status = ?", ctype.GoodsStatusTop).Count(&data.GoodsNum)
	global.DB.Model(models.SecKillModel{}).Count(&data.SecKillNum)
	global.DB.Model(models.OrderModel{}).Where("status not in ?", []int8{1, 6, 7}).Count(&data.SuccessOrderNum)
	global.DB.Model(models.UserLoginModel{}).Where("date(created_at) = date(now())").Count(&data.NewLoginCount)

	var orderList []models.OrderModel
	global.DB.Find(&orderList)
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
