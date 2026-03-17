package msg_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

func (MsgApi) MsgUserRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)
	claims := middleware.GetAuth(c)

	var list []models.MessageModel
	global.DB.Find(&list, "user_id = ? and id in ?", claims.UserID, cr.IDList)
	if len(list) > 0 {
		global.DB.Delete(&list)
	}
	msg := fmt.Sprintf("消息删除成功，共删除%d个", len(list))

	res.OkWithMsg(msg, c)

}
