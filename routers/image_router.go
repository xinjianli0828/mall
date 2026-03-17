package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/middleware"
)

func ImageRouter(g *gin.RouterGroup) {
	app := api.App.ImageApi
	g.POST("images/upload", middleware.AuthMiddleware, app.UploadView)
}
