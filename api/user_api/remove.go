package user_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

func (UserApi) UserRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)

	var userList []models.UserModel
	global.DB.Find(&userList, "id in ?", cr.IDList)
	if len(userList) > 0 {
		global.DB.Delete(&userList)
	}
	msg := fmt.Sprintf("用户删除成功，共删除%d个", len(userList))

	res.OkWithMsg(msg, c)

}
