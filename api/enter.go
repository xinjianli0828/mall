package api

import (
	"mall/api/captcha_api"
	"mall/api/car_api"
	"mall/api/comment_api"
	"mall/api/coupon_api"
	"mall/api/data_api"
	"mall/api/goods_api"
	"mall/api/image_api"
	"mall/api/msg_api"
	"mall/api/order_api"
	"mall/api/sec_kill_api"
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
	OrderApi      order_api.OrderApi
	CommentApi    comment_api.CommentApi
	MsgApi        msg_api.MsgApi
	SecKillApi    sec_kill_api.SecKillApi
	DataApi       data_api.DataApi
}

var App = new(Api)
