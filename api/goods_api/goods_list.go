package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type GoodsListRequest struct {
	models.PageInfo
	Category string `form:"category"`
}

type GoodsListResponse struct {
	models.GoodsModel
}

func (GoodsApi) GoodsListView(c *gin.Context) {
	var cr = middleware.GetBind[GoodsListRequest](c)

	_list, count, _ := common.QueryList(models.GoodsModel{
		Category: cr.Category,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Likes:    []string{"title"},
	})
	var list = make([]GoodsListResponse, 0)
	for _, model := range _list {
		list = append(list, GoodsListResponse{
			GoodsModel: model,
		})
	}
	res.OkWithList(list, count, c)
}
