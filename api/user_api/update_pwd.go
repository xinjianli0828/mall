package user_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/captcha"
	"mall/utils/pwd"
	"mall/utils/res"
)

type UpdatePwdRequest struct {
	OldPassword string `json:"oldPassword" binding:"required,max=64" label:"原来的密码"`
	Password    string `json:"password" binding:"required,max=64" label:"输入新密码"`
	RePassword  string `json:"rePassword" binding:"required,max=64" label:"再次输入新密码"`
	CaptchaID   string `json:"captchaID"`
	CaptchaCode string `json:"captchaCode"`
}

func (UserApi) UpdatePwdView(c *gin.Context) {
	cr := middleware.GetBind[UpdatePwdRequest](c)

	if global.Config.Site.Login.Captcha {
		if cr.CaptchaID == "" || cr.CaptchaCode == "" {
			res.FailWithMsg("请输入图片验证码", c)
			return
		}
		if !captcha.CaptchaStore.Verify(cr.CaptchaID, cr.CaptchaCode, true) {
			res.FailWithMsg("图片验证码验证失败", c)
			return
		}
	}

	if cr.Password != cr.RePassword {
		res.FailWithMsg("两次输入的密码不一致", c)
		return
	}

	claims := middleware.GetAuth(c)
	var user models.UserModel
	err := global.DB.Take(&user, "id = ?", claims.UserID).Error
	if err != nil {
		res.FailWithMsg("用户不存在", c)
		return
	}
	if !pwd.CompareHashAndPassword(user.Password, cr.OldPassword) {
		res.FailWithMsg("原密码错误", c)
		return
	}

	hashPwd := pwd.GenerateFromPassword(cr.Password)

	global.DB.Model(&user).Update("password", hashPwd)

	res.OkWithMsg("密码修改成功", c)

	return
}
