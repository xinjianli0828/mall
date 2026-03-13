package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/user_center_api/addr_api"
	"mall/api/user_center_api/collect_api"
	"mall/api/user_center_api/look_api"
	"mall/middleware"
	"mall/models"
)

func UserCenterRouter(g *gin.RouterGroup) {
	app := api.App.UserCenterApi
	{
		g.POST("user_center/look",
			middleware.BindJsonMiddleware[look_api.LookGoodsRequest],
			middleware.AuthMiddleware,
			app.LookApi.LookGoodsView)
		g.GET("user_center/look",
			middleware.BindQueryMiddleware[models.PageInfo],
			middleware.AuthMiddleware,
			app.LookApi.LookGoodsListView)
		g.DELETE("user_center/look",
			middleware.BindJsonMiddleware[models.IDListRequest],
			middleware.AuthMiddleware,
			app.LookApi.LookRemoveView)
	}
	{
		g.POST("user_center/collect",
			middleware.BindJsonMiddleware[collect_api.CollectGoodsRequest],
			middleware.AuthMiddleware,
			app.CollectApi.CollectGoodsView)
		g.GET("user_center/collect",
			middleware.BindQueryMiddleware[models.PageInfo],
			middleware.AuthMiddleware,
			app.CollectApi.CollectGoodsListView)
		g.DELETE("user_center/collect",
			middleware.BindJsonMiddleware[models.IDListRequest],
			middleware.AuthMiddleware,
			app.CollectApi.CollectRemoveView)
	}
	{
		g.POST("user_center/addr",
			middleware.BindJsonMiddleware[addr_api.AddrCreateRequest],
			middleware.AuthMiddleware,
			app.AddrApi.AddrCreateView)
		g.GET("user_center/addr",
			middleware.BindQueryMiddleware[models.PageInfo],
			middleware.AuthMiddleware,
			app.AddrApi.AddrListView)
		g.PUT("user_center/addr",
			middleware.BindJsonMiddleware[addr_api.AddrUpdateRequest],
			middleware.AuthMiddleware,
			app.AddrApi.AddrUpdateView)
		g.POST("user_center/addr/default",
			middleware.BindJsonMiddleware[models.IDRequest],
			middleware.AuthMiddleware,
			app.AddrApi.DefaultAddrView)
		g.DELETE("user_center/addr",
			middleware.BindJsonMiddleware[models.IDListRequest],
			middleware.AuthMiddleware,
			app.AddrApi.AddrRemoveView)
	}

}
