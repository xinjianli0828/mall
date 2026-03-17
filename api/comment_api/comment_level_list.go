package comment_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type CommentLevelListRequest struct {
	GoodsID uint `form:"goodsID" binding:"required"`
}
type CommentLevelListResponse struct {
	AllCount    int `json:"allCount"`
	ImageCount  int `json:"imageCount"`
	GreatCount  int `json:"greatCount"`
	MiddleCount int `json:"middleCount"`
	BadCount    int `json:"badCount"`
}

func (CommentApi) CommentLevelListView(c *gin.Context) {
	cr := middleware.GetBind[CommentLevelListRequest](c)

	var list []models.CommentModel
	data := CommentLevelListResponse{}
	global.DB.Find(&list, "goods_id = ?", cr.GoodsID)
	for _, model := range list {
		switch model.Level {
		case 1, 2:
			data.BadCount++
		case 3:
			data.MiddleCount++
		case 4, 5:
			data.GreatCount++
		}
		if len(model.Images) > 0 {
			data.ImageCount++
		}
	}
	data.AllCount = len(list)

	res.OkWithData(data, c)
}
