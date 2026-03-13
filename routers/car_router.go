package routers

import (
	"github.com/gin-gonic/gin"
	"mall/api"
	"mall/api/car_api"
	"mall/middleware"
	"mall/models"
)

func CarRouter(g *gin.RouterGroup) {
	app := api.App.CarApi

	g.POST("car",
		middleware.BindJsonMiddleware[car_api.CarCreateRequest],
		middleware.AuthMiddleware,
		app.CarCreateView)
	g.DELETE("car",
		middleware.BindJsonMiddleware[models.IDListRequest],
		middleware.AuthMiddleware,
		app.CarRemoveView)
	g.POST("car/collect",
		middleware.BindJsonMiddleware[car_api.CarCreateRequest],
		middleware.AuthMiddleware,
		app.CarToCollectView)
	g.POST("car/list",
		middleware.BindQueryMiddleware[models.PageInfo],
		middleware.AuthMiddleware,
		app.CarListView)
	g.PUT("car/num",
		middleware.BindJsonMiddleware[car_api.CarNumUpdateRequest],
		middleware.AuthMiddleware,
		app.CarNumUpdateView)

}
