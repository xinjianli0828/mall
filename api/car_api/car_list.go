package car_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/service/common"
	"mall/utils/res"
	"sort"
)

type CarListRequest struct {
	CarIDList    []uint `json:"carIDList"`
	CouponIDList []uint `json:"couponIDList"`
}

type GoodsInfo struct {
	CarID      uint                  `json:"carID"`
	GoodsID    uint                  `json:"goodsID"`
	Cover      string                `json:"cover"`
	Title      string                `json:"title"`
	Price      int                   `json:"price"`      // 实际价格
	TotalPrice int                   `json:"totalPrice"` // 商品的总价格
	PayPrice   int                   `json:"payPrice"`   // 实际的商品支付价格
	Inventory  *int                  `json:"inventory"`  // 库存 没写就是无限
	Num        int                   `json:"num"`        // 购买的数量
	Status     ctype.GoodsStatusType `json:"status"`     // 商品状态
	Used       bool                  `json:"used"`       // 是否选中
	CouponInfo *CouponInfo           `json:"couponInfo"` // 商品优惠券
}
type CouponInfo struct {
	ID          uint             `json:"id"`
	Type        ctype.CouponType `json:"type"`
	CouponPrice int              `json:"couponPrice"` // 能够优惠的金额
	Used        bool             `json:"used"`        // 是否选中
	Threshold   int              `json:"threshold"`   // 使用门槛
	SubPrice    int              `json:"subPrice"`    // 还差多少 为0就表示可选
	GoodsID     *uint            `json:"goodsID"`     // 关联的商品
}

type CarListResponse struct {
	GoodsList  []GoodsInfo  `json:"goodsList"`
	CouponList []CouponInfo `json:"couponList"`
	Count      int64        `json:"count"`      // 购物车商品的总数
	TotalPrice int          `json:"totalPrice"` // 优惠前的金额
	Price      int          `json:"price"`      // 优惠后的金额
}

func (CarApi) CarListView(c *gin.Context) {
	page := middleware.GetBind[models.PageInfo](c)

	var cr CarListRequest
	err := c.ShouldBindJSON(&cr)
	if err != nil {
		res.FailWithError(err, c)
		return
	}

	claims := middleware.GetAuth(c)

	_list, count, _ := common.QueryList(models.CarModel{
		UserID: claims.UserID,
	}, common.QueryOption{
		PageInfo: page,
		Where:    global.DB.Where("status = 0"),
		Likes:    []string{"goods_title"},
		Preloads: []string{"GoodsModel"},
	})

	// 我能用的商品优惠券
	var couponList []models.UserCouponModel
	global.DB.Preload("CouponModel").Find(&couponList, "user_id = ? and status = ? and end_time > now()", claims.UserID, ctype.CouponStatusNotUsed)

	var useCouponMap = map[uint]bool{}
	for _, u := range cr.CouponIDList {
		useCouponMap[u] = true
	}

	var couponInfoList = make([]CouponInfo, 0)
	var goodsCouponList = make([]CouponInfo, 0)
	var couponGoodsMap = map[uint]*CouponInfo{}
	for _, model := range couponList {
		info := CouponInfo{
			ID:          model.ID,
			Type:        model.CouponModel.Type,
			CouponPrice: model.CouponModel.CouponPrice,
			Used:        useCouponMap[model.ID],
			Threshold:   model.CouponModel.Threshold,
			GoodsID:     model.CouponModel.GoodsID,
			//SubPrice:
		}
		if model.CouponModel.GoodsID != nil {
			couponGoodsMap[*model.CouponModel.GoodsID] = &info
		}

		if model.CouponModel.Type == ctype.CouponGoodsType {
			goodsCouponList = append(goodsCouponList, info)
			continue
		}
		couponInfoList = append(couponInfoList, info)
	}

	var useCarMap = map[uint]bool{}
	for _, u := range cr.CarIDList {
		useCarMap[u] = true
	}

	sort.Slice(couponInfoList, func(i, j int) bool {
		return couponInfoList[i].Type < couponInfoList[j].Type
	})

	// 如果有商品优惠券，得判断有没有选择这个优惠券中指定的商品
	var totalPrice int
	var couponPrice int
	var goodsList []GoodsInfo
	for _, model := range _list {
		goods := GoodsInfo{
			GoodsID:    model.GoodsModel.ID,
			Cover:      model.GoodsModel.Images[0],
			Title:      model.GoodsModel.Title,
			Price:      model.Price,             // 商品加入到购物车价格
			TotalPrice: model.Price * model.Num, // 总价格
			PayPrice:   model.Price * model.Num, // 实际支付的商品总价格
			Inventory:  model.GoodsModel.Inventory,
			Num:        model.Num,
			Status:     model.GoodsModel.Status,
			Used:       useCarMap[model.ID],
			CarID:      model.ID,
			CouponInfo: couponGoodsMap[model.GoodsID],
		}

		if goods.Used {
			// 判断这个商品有没有我选择的商品优惠券
			for _, info := range goodsCouponList {
				if info.Used && info.Type == ctype.CouponGoodsType && *info.GoodsID == model.GoodsID && goods.TotalPrice >= info.Threshold {
					//  我选择的商品优惠券，我也选择了对应的商品
					goods.CouponInfo.Used = true
					goods.PayPrice -= goods.CouponInfo.CouponPrice
				}
			}
			totalPrice += goods.PayPrice
		}
		goodsList = append(goodsList, goods)
	}

	price := totalPrice - couponPrice
	// 算其他优惠券的优惠金额
	for _, info := range couponInfoList {
		if info.Used && info.Type != ctype.CouponGoodsType && price >= info.Threshold {
			price -= info.CouponPrice
			info.SubPrice = 0
		}
		// 不满足条件
		if price < info.Threshold {
			info.SubPrice = info.Threshold - price
		}
	}

	data := CarListResponse{
		Count:      count,
		GoodsList:  goodsList,
		CouponList: couponInfoList,
		TotalPrice: totalPrice,
		Price:      price,
	}

	res.OkWithData(data, c)
}
