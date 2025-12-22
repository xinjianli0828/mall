package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/user_api"
	"mall/middleware"
	"mall/models"
)

func UserRouter(g *gin.RouterGroup) {
	app := api.App.UserApi

	g.POST("users/login",
		middleware.BindJsonMiddleware[user_api.LoginRequest],
		app.LoginView)

	g.POST("users/register",
		middleware.BindJsonMiddleware[user_api.RegisterRequest],
		app.RegisterView)

	g.GET("users/detail",
		middleware.AuthMiddleware,
		app.UserDetailView)

	g.GET("users",
		middleware.LimitMiddleware(10),
		middleware.AdminMiddleware,
		middleware.BindQueryMiddleware[models.PageInfo],
		app.UserListView)

	g.POST("users/logout",
		middleware.AuthMiddleware,
		app.LogoutView)

	g.PUT("users/update_pwd",
		middleware.BindJsonMiddleware[user_api.UpdatePwdRequest],
		middleware.AuthMiddleware,
		app.UpdatePwdView)

	g.PUT("users/update_info",
		middleware.BindJsonMiddleware[user_api.UpdateInfoRequest],
		middleware.AuthMiddleware,
		app.UpdateInfoView)

	g.PUT("users/update_admin_info",
		middleware.BindJsonMiddleware[user_api.AdminUpdateInfoRequest],
		middleware.AdminMiddleware,
		app.AdminUpdateInfoView)

	g.DELETE("users",
		middleware.AdminMiddleware,
		middleware.BindJsonMiddleware[models.IDListRequest],
		app.UserRemoveView)
}
