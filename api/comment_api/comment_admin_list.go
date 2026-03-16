package comment_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type CommentAdminListRequest struct {
	models.PageInfo
	UserID uint `form:"userID"`
}

type CommentAdminListResponse struct {
	models.CommentModel
	GoodsID         uint   `json:"goodsID"`
	GoodsTitle      string `json:"goodsTitle"`
	UserNickname    string `json:"userNickname"`
	OrderGoodsPrice int    `json:"orderGoodsPrice"`
}

func (CommentApi) CommentAdminListView(c *gin.Context) {
	cr := middleware.GetBind[CommentAdminListRequest](c)

	_list, count, _ := common.QueryList(models.CommentModel{
		UserID: cr.UserID,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"OrderGoodsModel.GoodsModel", "UserModel"},
	})
	var list = make([]CommentAdminListResponse, 0)
	for _, model := range _list {
		list = append(list, CommentAdminListResponse{
			CommentModel:    model,
			GoodsID:         model.OrderGoodsModel.GoodsID,
			GoodsTitle:      model.OrderGoodsModel.GoodsModel.Title,
			UserNickname:    model.UserModel.Nickname,
			OrderGoodsPrice: model.OrderGoodsModel.Price,
		})
	}
	res.OkWithList(list, count, c)

}
