package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
	"time"
)

type OrderUserListRequest struct {
	models.PageInfo
	GoodsTitle string `form:"goodsTitle"`
	No         string `form:"no"`
}

type OrderUserGoodsInfo struct {
	GoodsID      uint   `json:"goodsID"`
	GoodsCover   string `json:"goodsCover"`
	GoodsTitle   string `json:"goodsTitle"`
	GoodsPrice   int    `json:"goodsPrice"`
	Num          int    `json:"num"`
	Note         string `json:"note"`
	OrderGoodsID uint   `json:"orderGoodsID"`
}
type OrderUserListResponse struct {
	ID             uint                 `json:"id"`
	CreatedAt      time.Time            `json:"createdAt"`
	No             string               `json:"no"`
	Status         int8                 `json:"status"`
	Price          int                  `json:"price"`
	CouponPrice    int                  `json:"couponPrice"`
	OrderGoodsList []OrderUserGoodsInfo `json:"orderGoodsList"`
}

func (OrderApi) OrderUserListView(c *gin.Context) {
	cr := middleware.GetBind[OrderUserListRequest](c)

	query := global.DB.Where("")
	if cr.GoodsTitle != "" {
		claims := middleware.GetAuth(c)
		var goodsIDList []uint
		global.DB.Model(models.GoodsModel{}).Where("title like ?", "%"+cr.GoodsTitle+"%").
			Select("id").Scan(&goodsIDList)

		var orderIDList []uint
		if len(goodsIDList) > 0 {
			global.DB.Model(models.OrderGoodsModel{}).Where("user_id = ? and goods_id in ?", claims.UserID, goodsIDList).
				Select("order_id").Scan(&orderIDList)
		}
		if len(orderIDList) > 0 {
			query.Where("id in ?", orderIDList)
		}

	}

	_list, count, _ := common.QueryList(models.OrderModel{No: cr.No}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"OrderGoodsList.GoodsModel"},
		Where:    query,
	})
	var list = make([]OrderUserListResponse, 0)
	for _, model := range _list {
		var goodsList = make([]OrderUserGoodsInfo, 0)
		for _, goodsModel := range model.OrderGoodsList {
			goodsList = append(goodsList, OrderUserGoodsInfo{
				GoodsID:      goodsModel.GoodsID,
				GoodsCover:   goodsModel.GoodsModel.GetCover(),
				GoodsTitle:   goodsModel.GoodsModel.Title,
				GoodsPrice:   goodsModel.GoodsModel.Price,
				Num:          goodsModel.Num,
				Note:         goodsModel.Note,
				OrderGoodsID: goodsModel.ID,
			})
		}
		list = append(list, OrderUserListResponse{
			ID:             model.ID,
			CreatedAt:      model.CreatedAt,
			No:             model.No,
			Status:         model.Status,
			Price:          model.Price,
			CouponPrice:    model.Coupon,
			OrderGoodsList: goodsList,
		})
	}
	res.OkWithList(list, count, c)

}
