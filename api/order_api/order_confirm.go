package order_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
	"sort"
)

type OrderGoodsInfo struct {
	GoodsID uint   `json:"goodsID"`
	Num     int    `json:"num"`
	Note    string `json:"note"` // 备注
}
type OrderConfirmRequest struct {
	OrderGoodsList []OrderGoodsInfo `json:"orderGoodsList"`
	CouponIDList   *[]uint          `json:"couponIDList"`
}

type GoodsInfo struct {
	GoodsID   uint                  `json:"goodsID"`
	Cover     string                `json:"cover"`
	Title     string                `json:"title"`
	Price     int                   `json:"price"`     // 实际价格
	Inventory *int                  `json:"inventory"` // 库存 没写就是无限
	Num       int                   `json:"num"`       // 购买的数量
	Status    ctype.GoodsStatusType `json:"status"`    // 商品状态
}
type CouponInfo struct {
	ID          uint             `json:"id"`
	Type        ctype.CouponType `json:"type"`
	CouponPrice int              `json:"couponPrice"` // 能够优惠的金额
	Threshold   int              `json:"threshold"`   // 使用门槛
	GoodsID     *uint            `json:"goodsID"`     // 关联的商品
}

type OrderConfirmResponse struct {
	GoodsList  []GoodsInfo  `json:"goodsList"`
	CouponList []CouponInfo `json:"couponList"`
	Price      int          `json:"price"` // 优惠后的金额
}

func (OrderApi) OrderConfirmView(c *gin.Context) {
	cr := middleware.GetBind[OrderConfirmRequest](c)
	claims := middleware.GetAuth(c)

	// 算出商品列表
	var goodsIDList []uint
	var orderGoodsMap = map[uint]OrderGoodsInfo{}
	for _, info := range cr.OrderGoodsList {
		goodsIDList = append(goodsIDList, info.GoodsID)
		orderGoodsMap[info.GoodsID] = info
	}

	var goodsList []models.GoodsModel
	global.DB.Find(&goodsList, "id in ?", goodsIDList)

	var goodsMap = map[uint]models.GoodsModel{}
	for _, model := range goodsList {
		goodsMap[model.ID] = model
	}
	var price int
	var goodsInfoList []GoodsInfo
	for _, i2 := range cr.OrderGoodsList {
		info := goodsMap[i2.GoodsID]
		price += info.Price * i2.Num
		goodsInfoList = append(goodsInfoList, GoodsInfo{
			GoodsID:   i2.GoodsID,
			Cover:     info.GetCover(),
			Title:     info.Title,
			Price:     info.Price * i2.Num,
			Inventory: info.Inventory,
			Num:       i2.Num,
			Status:    info.Status,
		})
	}

	// 我能用的商品优惠券
	var couponList []models.UserCouponModel
	query := global.DB.Where("user_id = ? and status = ? and end_time > now()", claims.UserID, ctype.CouponStatusNotUsed)
	if cr.CouponIDList != nil {
		// 传了
		query.Where("id in ?", *cr.CouponIDList)
	}
	global.DB.Where(query).Preload("CouponModel").Find(&couponList)

	var couponInfoList = make([]CouponInfo, 0)
	for _, model := range couponList {
		info := CouponInfo{
			ID:          model.ID,
			Type:        model.CouponModel.Type,
			CouponPrice: model.CouponModel.CouponPrice,
			Threshold:   model.CouponModel.Threshold,
			GoodsID:     model.CouponModel.GoodsID,
		}
		if model.CouponModel.Type == ctype.CouponGoodsType && model.CouponModel.GoodsID != nil {
			goodsInfo, ok := goodsMap[*model.CouponModel.GoodsID]
			if ok {
				goodsPrice := orderGoodsMap[goodsInfo.ID].Num * goodsInfo.Price
				if goodsPrice >= model.CouponModel.Threshold {
					price -= model.CouponModel.CouponPrice
				}
			}
		}
		couponInfoList = append(couponInfoList, info)
	}

	sort.Slice(couponInfoList, func(i, j int) bool {
		return couponInfoList[i].Type < couponInfoList[j].Type
	})

	for _, info := range couponInfoList {
		if info.Type != ctype.CouponGoodsType && price >= info.Threshold {
			price -= info.CouponPrice
		}
	}

	data := OrderConfirmResponse{
		GoodsList:  goodsInfoList,
		CouponList: couponInfoList,
		Price:      price,
	}
	res.OkWithData(data, c)
}
