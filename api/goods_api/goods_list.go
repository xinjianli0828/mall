package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type GoodsListRequest struct {
	models.PageInfo
	SecKill  *bool  `form:"secKill"`
	Category string `form:"category"`
}

type GoodsListResponse struct {
	models.GoodsModel
	BuyUserNum int `json:"buyUserNum"` // 购买人数
}

func (GoodsApi) GoodsListView(c *gin.Context) {
	var cr = middleware.GetBind[GoodsListRequest](c)

	query := global.DB.Where("")
	if cr.SecKill != nil {
		query.Where("sec_kill = ?", *cr.SecKill)
	}
	_list, count, _ := common.QueryList(models.GoodsModel{
		Category: cr.Category,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Likes:    []string{"title"},
		Preloads: []string{"UserBuyGoodsList"},
		Where:    query,
	})
	var list = make([]GoodsListResponse, 0)
	for _, model := range _list {
		list = append(list, GoodsListResponse{
			GoodsModel: model,
			BuyUserNum: len(model.UserBuyGoodsList),
		})
	}
	res.OkWithList(list, count, c)
}
