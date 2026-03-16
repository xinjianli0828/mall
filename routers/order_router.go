package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/order_api"
	"mall/middleware"
	"mall/models"
)

func OrderRouter(g *gin.RouterGroup) {
	app := api.App.OrderApi
	g.POST("order/confirm",
		middleware.BindJsonMiddleware[order_api.OrderConfirmRequest],
		middleware.AuthMiddleware,
		app.OrderConfirmView)
	g.POST("order/pay",
		middleware.BindJsonMiddleware[order_api.OrderPayRequest],
		middleware.AuthMiddleware,
		app.OrderPayView)
	g.GET("order/status",
		middleware.BindQueryMiddleware[order_api.OrderStatusRequest],
		middleware.AuthMiddleware,
		app.OrderStatusView)
	g.GET("order/admin",
		middleware.BindQueryMiddleware[order_api.OrderAdminListRequest],
		middleware.AdminMiddleware,
		app.OrderAdminListView)
	g.PUT("order/user",
		middleware.BindJsonMiddleware[order_api.OrderUserListRequest],
		middleware.AuthMiddleware,
		app.OrderUserListView)
	g.POST("order/send_out_goods",
		middleware.BindJsonMiddleware[order_api.OrderSendOutGoodsRequest],
		middleware.AdminMiddleware,
		app.OrderSendOutGoodsView)
	g.POST("order/rev_goods",
		middleware.BindJsonMiddleware[order_api.OrderRevRequest],
		middleware.AuthMiddleware,
		app.OrderRevGoodsView)
	g.GET("order/detail/:id",
		middleware.BindUriMiddleware[models.IDRequest],
		middleware.AuthMiddleware,
		app.OrderDetailView)
	g.POST("order/callback",
		middleware.BindJsonMiddleware[order_api.OrderPayCallbackRequest],
		app.OrderPayCallbackView)
	g.GET("order/pay/page",
		middleware.BindUriMiddleware[order_api.OrderPayDetailRequest],
		app.OrderPayCallbackView)
	g.DELETE("order/admin",
		middleware.BindJsonMiddleware[models.IDListRequest],
		middleware.AdminMiddleware,
		app.OrderAdminRemoveView)
	g.DELETE("order/user",
		middleware.BindJsonMiddleware[models.IDListRequest],
		middleware.AuthMiddleware,
		app.OrderUserRemoveView)
}
