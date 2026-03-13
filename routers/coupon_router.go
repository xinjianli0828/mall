package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/coupon_api"
	"mall/middleware"
	"mall/models"
)

func CouponRouter(g *gin.RouterGroup) {
	app := api.App.CouponApi
	g.POST("coupon/create",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[coupon_api.CouponCreateRequest],
		app.CouponCreateView)

	g.GET("coupon",
		middleware.LimitMiddleware(10),
		middleware.AdminMiddleware,
		middleware.BindQueryMiddleware[models.PageInfo],
		app.CouponListView)

	g.DELETE("coupons",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[models.IDListRequest],
		app.CouponRemoveView)

	g.GET("coupon/acceptable",
		middleware.BindQueryMiddleware[models.PageInfo],
		app.CouponUserAcceptableListView)

	g.POST("coupons/receive",
		middleware.AuthMiddleware,
		middleware.BindJsonMiddleware[coupon_api.UserReceiveCouponRequest],
		app.UserReceiveCouponView)

	g.GET("coupons/user",
		middleware.AuthMiddleware,
		middleware.BindJsonMiddleware[coupon_api.UserCouponListRequest],
		app.UserCouponListView)

}
