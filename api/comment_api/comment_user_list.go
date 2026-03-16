package comment_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type CommentUserListRequest struct {
	models.PageInfo
}

type CommentUserListResponse struct {
	models.CommentModel
	GoodsID    uint   `json:"goodsID"`
	GoodsTitle string `json:"goodsTitle"`
}

func (CommentApi) CommentUserListView(c *gin.Context) {
	cr := middleware.GetBind[CommentUserListRequest](c)
	claims := middleware.GetAuth(c)

	_list, count, _ := common.QueryList(models.CommentModel{
		UserID: claims.UserID,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"OrderGoodsModel.GoodsModel"},
	})
	var list = make([]CommentUserListResponse, 0)
	for _, model := range _list {
		list = append(list, CommentUserListResponse{
			CommentModel: model,
			GoodsID:      model.OrderGoodsModel.GoodsID,
			GoodsTitle:   model.OrderGoodsModel.GoodsModel.Title,
		})
	}
	res.OkWithList(list, count, c)

}
