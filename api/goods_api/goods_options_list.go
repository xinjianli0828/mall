package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

type GoodsOptionsListResponse struct {
	ID    uint   `json:"id"`
	Cover string `json:"cover"` //封面图
	Title string `json:"title"` //商品名
}

func (GoodsApi) GoodsOptionsListView(c *gin.Context) {
	var list = make([]GoodsOptionsListResponse, 0)
	var goods []models.GoodsModel
	global.DB.Find(&goods, "status = ?", ctype.GoodsStatusTop)
	for _, good := range goods {
		list = append(list, GoodsOptionsListResponse{
			ID:    good.ID,
			Cover: good.Images[0],
			Title: good.Title,
		})
	}
	res.OkWithData(list, c)
}
