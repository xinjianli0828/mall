package routers

import (
	"mall/api"
	"mall/middleware"
	"github.com/gin-gonic/gin"
)

func ImageRouter(g *gin.RouterGroup) {
	app := api.App.ImageApi
	g.POST("images/upload", middleware.AuthMiddleware, app.UploadView)
}
