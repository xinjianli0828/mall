package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/service/common"
	"mall/utils/res"
)

type GoodsIndexListRequest struct {
	models.PageInfo
	Category string `form:"category"`
}
type GoodsIndexListResponse struct {
	ID       uint   `json:"id"`
	Cover    string `json:"cover"`
	Title    string `json:"title"`
	Price    int    `json:"price"`
	SalesNum int    `json:"salesNum"` // 销量
}

func (GoodsApi) GoodsIndexListView(c *gin.Context) {
	var cr = middleware.GetBind[GoodsIndexListRequest](c)

	// sort price desc sales_num desc
	sortMap := map[string]bool{
		"":               true,
		"price desc":     true,
		"price asc":      true,
		"sales_num asc":  true,
		"sales_num desc": true,
	}
	_, ok := sortMap[cr.Order]
	if !ok {
		res.FailWithMsg("排序字段错误", c)
		return
	}
	_list, count, _ := common.QueryList(models.GoodsModel{
		Category: cr.Category,
		Status:   ctype.GoodsStatusTop,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
	})
	var list = make([]GoodsIndexListResponse, 0)
	for _, model := range _list {
		list = append(list, GoodsIndexListResponse{
			ID:       model.ID,
			Cover:    model.Images[0],
			Title:    model.Title,
			Price:    model.Price,
			SalesNum: model.SalesNum,
		})
	}
	res.OkWithList(list, count, c)
}
