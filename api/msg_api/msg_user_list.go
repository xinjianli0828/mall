package msg_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type MsgUserListRequest struct {
	models.PageInfo
	IsRead *bool `form:"isRead"`
}
type MsgUserListResponse struct {
	models.MessageModel
	GoodsTitle string `json:"goodsTitle"`
	GoodsID    uint   `json:"goodsID"`
}

func (MsgApi) MsgUserListView(c *gin.Context) {
	cr := middleware.GetBind[MsgUserListRequest](c)
	claims := middleware.GetAuth(c)
	query := global.DB.Where("")
	if cr.IsRead != nil {
		query.Where("is_read = ?", *cr.IsRead)
	}
	cr.PageInfo.Order = "is_read,created_at desc"
	_list, count, _ := common.QueryList(models.MessageModel{
		UserID: claims.UserID,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"GoodsModel"},
		Where:    query,
	})
	var list = make([]MsgUserListResponse, 0)
	for _, model := range _list {
		list = append(list, MsgUserListResponse{
			MessageModel: model,
			GoodsTitle:   model.GoodsModel.Title,
			GoodsID:      model.GoodsID,
		})
	}

	res.OkWithList(list, count, c)
}
