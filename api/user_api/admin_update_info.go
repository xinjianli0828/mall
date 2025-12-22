package user_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

type AdminUpdateInfoRequest struct {
	UserID   uint       `json:"userID" binding:"required"`
	Avatar   string     `json:"avatar" binding:"required,max=256"`
	Nickname string     `json:"nickname" binding:"required,max=32"`
	RoleID   ctype.Role `json:"roleID"`
}

func (UserApi) AdminUpdateInfoView(c *gin.Context) {
	cr := middleware.GetBind[AdminUpdateInfoRequest](c)
	var user models.UserModel
	err := global.DB.Take(&user, cr.UserID).Error
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}

	global.DB.Model(&user).Updates(models.UserModel{
		Avatar:   cr.Avatar,
		Nickname: cr.Nickname,
		RoleID:   cr.RoleID,
	})

	res.OkWithMsg("用户信息修改成功", c)
	return
}
