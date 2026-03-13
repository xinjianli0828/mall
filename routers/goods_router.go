package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/goods_api"
	"mall/middleware"
	"mall/models"
)

func GoodsRouter(g *gin.RouterGroup) {
	app := api.App.GoodsApi

	g.POST("goods",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[goods_api.GoodsAddRequest],
		app.GoodsAddView)

	g.PUT("goods",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[goods_api.GoodsUpdateRequest],
		app.GoodsUpdateView)

	g.GET("goods/admin",
		middleware.AdminMiddleware,
		middleware.BindQueryMiddleware[goods_api.GoodsListRequest],
		app.GoodsListView)

	g.GET("goods/options/admin",
		middleware.AdminMiddleware,
		app.GoodsOptionsListView)

	g.DELETE("goods/remove",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[models.IDListRequest],
		app.GoodsRemoveView)

	g.PUT("goods/status",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[goods_api.GoodsStatusUpdateRequest],
		app.GoodsStatusUpdateView)

	g.GET("goods/:id",
		middleware.BindUriMiddleware[models.IDRequest],
		app.GoodsDetailView)

	g.GET("goods/category",
		app.GoodsCategoryListView)

	g.GET("goods/index",
		middleware.BindQueryMiddleware[goods_api.GoodsIndexListRequest],
		app.GoodsIndexListView)

}
