package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/sec_kill_api"
	"mall/middleware"
	"mall/models"
)

func SecKillRouter(g *gin.RouterGroup) {
	app := api.App.SecKillApi
	g.POST("sec_kill",
		middleware.BindJsonMiddleware[sec_kill_api.CreateRequest],
		middleware.AdminMiddleware,
		app.CreateView)
	g.GET("sec_kill",
		middleware.BindQueryMiddleware[sec_kill_api.ListRequest],
		middleware.AdminMiddleware,
		app.ListView)
	g.DELETE("sec_kill",
		middleware.BindJsonMiddleware[models.IDListRequest],
		middleware.AdminMiddleware,
		app.RemoveView)
	g.GET("sec_kill/date",
		app.IndexDateListView)
	g.GET("sec_kill/list",
		middleware.BindQueryMiddleware[sec_kill_api.IndexSecKillGoodsListRequest],
		app.IndexSecKillGoodsListView)
	g.POST("sec_kill/user",
		middleware.LimitMiddleware(100),
		middleware.BindJsonMiddleware[sec_kill_api.SecKillRequest],
		middleware.AuthMiddleware,
		app.SecKillView)
	g.POST("sec_kill/detail",
		middleware.LimitMiddleware(100),
		middleware.BindJsonMiddleware[sec_kill_api.SecKillDetailRequest],
		middleware.AuthMiddleware,
		app.SecKillDetailView)
	g.POST("sec_kill/order",
		middleware.BindJsonMiddleware[sec_kill_api.SecKillOrderRequest],
		middleware.AuthMiddleware,
		app.SecKillOrderView)
}
