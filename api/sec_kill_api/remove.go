package sec_kill_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

func (SecKillApi) RemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)

	var list []models.SecKillModel
	global.DB.Find(&list, "id in ?", cr.IDList)
	if len(list) > 0 {
		global.DB.Delete(&list)
	}
	msg := fmt.Sprintf("秒杀商品删除成功，共删除%d个", len(list))

	res.OkWithMsg(msg, c)

}
