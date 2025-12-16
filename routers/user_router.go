package routers

import (
	"mall/api"
	"mall/api/user_api"
	"mall/middleware"
	"mall/models"
	"github.com/gin-gonic/gin"
)

func UserRouter(g *gin.RouterGroup) {
	app := api.App.UserApi
	g.POST("users/login",
		middleware.LimitMiddleware(2),
		middleware.BindJsonMiddleware[user_api.LoginRequest],
		app.LoginView)
	g.GET("users",
		middleware.LimitMiddleware(10),
		middleware.AdminMiddleware,
		middleware.BindQueryMiddleware[models.PageInfo],
		app.UserListView)
	g.POST("users/logout",
		middleware.AuthMiddleware,
		app.LogoutView)
}
