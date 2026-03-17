package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/msg_api"
	"mall/middleware"
	"mall/models"
)

func MsgRouter(g *gin.RouterGroup) {
	app := api.App.MsgApi
	g.GET("msg/user",
		middleware.BindQueryMiddleware[msg_api.MsgUserListRequest],
		middleware.AuthMiddleware,
		app.MsgUserListView)
	g.GET("msg/admin",
		middleware.BindQueryMiddleware[msg_api.MsgAdminListRequest],
		middleware.AdminMiddleware,
		app.MsgAdminListView)
	g.GET("msg/read/:id",
		middleware.BindUriMiddleware[models.IDRequest],
		middleware.AuthMiddleware,
		app.MsgReadView)
	g.DELETE("msg/user",
		middleware.BindJsonMiddleware[models.IDListRequest],
		middleware.AuthMiddleware,
		app.MsgUserRemoveView)
	g.DELETE("msg/admin",
		middleware.BindJsonMiddleware[models.IDListRequest],
		middleware.AdminMiddleware,
		app.MsgAdminRemoveView)
}
