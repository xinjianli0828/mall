package msg_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type MsgAdminListRequest struct {
	models.PageInfo
	UserID uint `form:"userID"`
}
type MsgAdminListResponse struct {
	models.MessageModel
	GoodsTitle   string `json:"goodsTitle"`
	GoodsID      uint   `json:"goodsID"`
	UserNickname string `json:"userNickname"`
}

func (MsgApi) MsgAdminListView(c *gin.Context) {
	cr := middleware.GetBind[MsgAdminListRequest](c)
	_list, count, _ := common.QueryList(models.MessageModel{
		UserID: cr.UserID,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"GoodsModel", "UserModel"},
	})
	var list = make([]MsgAdminListResponse, 0)
	for _, model := range _list {
		list = append(list, MsgAdminListResponse{
			MessageModel: model,
			GoodsTitle:   model.GoodsModel.Title,
			GoodsID:      model.GoodsID,
			UserNickname: model.UserModel.Nickname,
		})
	}

	res.OkWithList(list, count, c)
}
