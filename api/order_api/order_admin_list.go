package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type OrderAdminListRequest struct {
	models.PageInfo
	UserID uint   `form:"userID"`
	No     string `form:"no"`
	Status int8   `form:"status"`
}

type OrderAdminGoodsInfo struct {
	GoodsID      uint   `json:"goodsID"`
	GoodsCover   string `json:"goodsCover"`
	GoodsTitle   string `json:"goodsTitle"`
	Status       int8   `json:"status"`
	OrderGoodsID uint   `json:"orderGoodsID"`
}
type OrderAdminListResponse struct {
	models.OrderModel
	UserNickname   string                `json:"userNickname"`
	OrderGoodsList []OrderAdminGoodsInfo `json:"orderGoodsList"`
}

func (OrderApi) OrderAdminListView(c *gin.Context) {
	cr := middleware.GetBind[OrderAdminListRequest](c)

	_list, count, _ := common.QueryList(models.OrderModel{UserID: cr.UserID, No: cr.No, Status: cr.Status}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"UserModel", "OrderGoodsList.GoodsModel"},
	})
	var list = make([]OrderAdminListResponse, 0)
	for _, model := range _list {
		var goodsList = make([]OrderAdminGoodsInfo, 0)
		for _, goodsModel := range model.OrderGoodsList {
			goodsList = append(goodsList, OrderAdminGoodsInfo{
				GoodsID:      goodsModel.GoodsID,
				GoodsCover:   goodsModel.GoodsModel.GetCover(),
				GoodsTitle:   goodsModel.GoodsModel.Title,
				OrderGoodsID: goodsModel.ID,
				Status:       goodsModel.Status,
			})
		}
		list = append(list, OrderAdminListResponse{
			OrderModel:     model,
			UserNickname:   model.UserModel.Nickname,
			OrderGoodsList: goodsList,
		})
	}
	res.OkWithList(list, count, c)

}
