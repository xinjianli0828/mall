package order_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

func (OrderApi) OrderAdminRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)

	var list []models.OrderModel
	global.DB.Unscoped().Find(&list, "id in ?", cr.IDList)
	if len(list) > 0 {
		global.DB.Unscoped().Delete(&list)
	}
	msg := fmt.Sprintf("订单删除成功，共删除%d个", len(list))

	res.OkWithMsg(msg, c)

}
