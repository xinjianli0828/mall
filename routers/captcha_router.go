package routers

import (
	"mall/api"
	"github.com/gin-gonic/gin"
)

func CaptchaRouter(g *gin.RouterGroup) {
	app := api.App.CaptchaApi
	g.GET("captcha/generate", app.GenerateView)
}
