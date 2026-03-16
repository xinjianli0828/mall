package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/comment_api"
	"mall/middleware"
)

func CommentRouter(g *gin.RouterGroup) {
	app := api.App.CommentApi
	g.POST("comment/creat",
		middleware.BindJsonMiddleware[comment_api.CommentOrderGoodsRequest],
		middleware.AuthMiddleware,
		app.CommentCreateView)
	g.GET("comment/user",
		middleware.BindJsonMiddleware[comment_api.CommentUserListRequest],
		middleware.AuthMiddleware,
		app.CommentUserListView)
	g.GET("comment/admin",
		middleware.BindJsonMiddleware[comment_api.CommentAdminListRequest],
		middleware.AdminMiddleware,
		app.CommentAdminListView)
}
