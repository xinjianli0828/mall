package msg_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type MsgReadResponse struct {
	MsgList []string `json:"msgList"`
}

func (MsgApi) MsgReadView(c *gin.Context) {
	cr := middleware.GetBind[models.IDRequest](c)
	claims := middleware.GetAuth(c)
	var msg models.MessageModel
	err := global.DB.Take(&msg, "user_id = ? and id =?", claims.UserID, cr.ID).Error
	if err != nil {
		res.FailWithMsg("消息不存在", c)
		return
	}

	if !msg.IsRead {
		global.DB.Model(&msg).Update("is_read", true)
	}

	res.OkWithData(MsgReadResponse{MsgList: msg.MsgList}, c)
}
