package user_api

import (
	"github.com/gin-gonic/gin"
	"mall/core"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/captcha"
	"mall/utils/pwd"
	"mall/utils/random"
	"mall/utils/res"
)

type RegisterRequest struct {
	Username    string `json:"username" binding:"required,max=16" label:"用户名"`
	Password    string `json:"password" binding:"required,max=64" label:"密码"`
	RePassword  string `json:"rePassword" binding:"required,max=64" label:"再次输入密码"`
	CaptchaID   string `json:"captchaID"`
	CaptchaCode string `json:"captchaCode"`
}

func (UserApi) RegisterView(c *gin.Context) {
	cr := middleware.GetBind[RegisterRequest](c)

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

	var user models.UserModel
	err := global.DB.Take(&user, "username = ?", cr.Username).Error
	if err == nil {
		res.FailWithMsg("用户名已存在", c)
		return
	}

	hashPwd := pwd.GenerateFromPassword(cr.Password)

	user = models.UserModel{
		Username: cr.Username,
		Nickname: "注册用户" + random.RandStr(5),
		Password: hashPwd,
		RoleID:   ctype.UserRole, // 默认为普通用户
		Ip:       c.ClientIP(),
		Addr:     core.GetAddr(c.ClientIP()), // 获取地址

	}
	err = global.DB.Create(&user).Error
	if err != nil {
		res.FailWithMsg("注册失败", c)
		return
	}

	res.OkWithMsg("注册成功", c)

	return
}
