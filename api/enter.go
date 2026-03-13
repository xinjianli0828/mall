package api

import (
	"mall/api/captcha_api"
	"mall/api/car_api"
	"mall/api/coupon_api"
	"mall/api/goods_api"
	"mall/api/image_api"
	"mall/api/user_api"
	"mall/api/user_center_api"
)

type Api struct {
	UserApi       user_api.UserApi
	ImageApi      image_api.ImageApi
	CaptchaApi    captcha_api.CaptchaApi
	GoodsApi      goods_api.GoodsApi
	CouponApi     coupon_api.CouponApi
	UserCenterApi user_center_api.UserCenterApi
	CarApi        car_api.CarApi
}

var App = new(Api)
