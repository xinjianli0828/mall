package user_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type UpdateInfoRequest struct {
	Avatar   string `json:"avatar" binding:"required,max=256"`
	Nickname string `json:"nickname" binding:"required,max=32"`
}

func (UserApi) UpdateInfoView(c *gin.Context) {
	cr := middleware.GetBind[UpdateInfoRequest](c)
	claims := middleware.GetAuth(c)
	var user models.UserModel
	err := global.DB.Take(&user, claims.UserID).Error
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}

	global.DB.Model(&user).Updates(map[string]any{
		"avatar":   cr.Avatar,
		"nickname": cr.Nickname,
	})

	res.OkWithMsg("用户信息修改成功", c)
	return
}
