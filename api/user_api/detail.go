package user_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

func (UserApi) UserDetailView(c *gin.Context) {
	claims := middleware.GetAuth(c)
	var user models.UserModel
	err := global.DB.Take(&user, claims.UserID).Error
	if err != nil {
		res.FailWithMsg("获取用户信息失败", c)
		return
	}
	res.OkWithData(user, c)
}
