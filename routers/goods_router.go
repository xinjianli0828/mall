package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/goods_api"
	"mall/middleware"
)

func GoodsRouter(g *gin.RouterGroup) {
	app := api.App.GoodsApi

	g.POST("goods",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[goods_api.GoodsAddRequest],
		app.GoodsAddView)
	g.GET("goods/admin",
		middleware.AdminMiddleware,
		middleware.BindQueryMiddleware[goods_api.GoodsListRequest],
		app.GoodsListView)

}
