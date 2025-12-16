package api

import (
	"mall/api/captcha_api"
	"mall/api/image_api"
	"mall/api/user_api"
)

type Api struct {
	UserApi    user_api.UserApi
	ImageApi   image_api.ImageApi
	CaptchaApi captcha_api.CaptchaApi
}

var App = new(Api)
