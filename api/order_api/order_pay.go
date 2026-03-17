package order_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/service/redis_ser/redis_delay"
	"mall/utils/pay_service"
	"mall/utils/random"
	"mall/utils/res"
	"sort"
	"sync"
)

type OrderPayRequest struct {
	AddrID         uint             `json:"addrID" binding:"required"`
	PayType        int8             `json:"payType" binding:"required,oneof=1 2 3"` // 1 站内支付 2 微信 3 支付宝
	OrderGoodsList []OrderGoodsInfo `json:"orderGoodsList" binding:"required"`
	CouponIDList   []uint           `json:"couponIDList"`
	CarIDList      []uint           `json:"carIDList"` // 如果是从购物车过来的，在下单之后，购物车列表就暂时看不到了
}
type OrderPayResponse struct {
	No     string `json:"no"` // 订单号
	PayUrl string `json:"payUrl"`
	Price  int    `json:"price"`
}

var lock = sync.Mutex{}

func (OrderApi) OrderPayView(c *gin.Context) {
	// 1.校验
	cr := middleware.GetBind[OrderPayRequest](c)
	claims := middleware.GetAuth(c)
	// 校验地址是否正确
	var addr models.AddrModel
	err := global.DB.Take(&addr, "user_id = ? and id = ?", claims.UserID, cr.AddrID).Error
	if err != nil {
		res.FailWithMsg("地址不存在", c)
		return
	}
	// 如果是购物车来的，有没有重复下单
	if len(cr.CarIDList) > 0 {
		var carList []models.CarModel
		global.DB.Find(&carList, "id in ? and user_id = ? and status = 0", cr.CarIDList, claims.UserID)
		if len(carList) != len(cr.CarIDList) {
			res.FailWithMsg("存在购物车商品重复下单", c)
			return
		}
	}

	lock.Lock()
	defer lock.Unlock()
	// 优惠券校验
	var myCouponList []models.UserCouponModel
	var goodsCouponMap = map[uint]models.UserCouponModel{}
	query := global.DB.Where("id in ? and user_id = ? and status = ? and end_time > now()", cr.CouponIDList, claims.UserID, ctype.CouponStatusNotUsed)
	global.DB.Where(query).Preload("CouponModel").Find(&myCouponList)
	if len(cr.CouponIDList) != len(myCouponList) {
		res.FailWithMsg("优惠券校验失败", c)
		return
	}
	for _, model := range myCouponList {
		if model.CouponModel.Type == ctype.CouponGoodsType && model.CouponModel.GoodsID != nil {
			goodsCouponMap[model.ID] = model
		}
	}

	// 库存校验
	// 找商品
	var goodsIDList []uint
	var orderGoodsMap = map[uint]OrderGoodsInfo{}
	for _, info := range cr.OrderGoodsList {
		goodsIDList = append(goodsIDList, info.GoodsID)
		orderGoodsMap[info.GoodsID] = info
	}
	var goodsList []models.GoodsModel
	global.DB.Find(&goodsList, "id in ? and status = ?", goodsIDList, ctype.GoodsStatusTop)
	if len(goodsList) != len(cr.OrderGoodsList) {
		res.FailWithMsg("存在未上架商品，请检查", c)
		return
	}
	var price int
	var couponPrice int
	type GoodsInfo struct {
		models.GoodsModel
		GoodsPrice int
	}
	var goodsMap = map[uint]GoodsInfo{}
	for _, goodsModel := range goodsList {
		// 判断库存
		info := orderGoodsMap[goodsModel.ID]
		if goodsModel.Inventory != nil {
			if info.Num > *goodsModel.Inventory {
				res.FailWithMsg(fmt.Sprintf("商品%s库存不足", goodsModel.Title), c)
				return
			}
		}

		goodsPrice := info.Num * goodsModel.Price
		userCoupon, ok := goodsCouponMap[info.GoodsID]
		if ok && goodsPrice >= userCoupon.CouponModel.Threshold {
			goodsPrice -= userCoupon.CouponModel.CouponPrice
			couponPrice += userCoupon.CouponModel.CouponPrice
		}

		price += goodsPrice
		goodsMap[goodsModel.ID] = GoodsInfo{
			GoodsModel: goodsModel,
			GoodsPrice: goodsPrice,
		}
	}

	//
	var myOrderList []models.OrderModel
	global.DB.Order("created_at desc").Preload("OrderGoodsList").
		Find(&myOrderList, "user_id = ? and status = 1 and  created_at > DATE_SUB(NOW(), INTERVAL 15 MINUTE)", claims.UserID)

	if len(myOrderList) > 0 {

		for _, model := range myOrderList {
			// 挨个判断订单里面 商品和我传进去的商品是否重复
			if len(model.OrderGoodsList) != len(cr.OrderGoodsList) {
				continue
			}
			var repeat = true
			sort.Slice(model.OrderGoodsList, func(i, j int) bool {
				return model.OrderGoodsList[i].GoodsID < model.OrderGoodsList[j].GoodsID
			})
			sort.Slice(cr.OrderGoodsList, func(i, j int) bool {
				return cr.OrderGoodsList[i].GoodsID < cr.OrderGoodsList[j].GoodsID
			})
			for i := 0; i < len(model.OrderGoodsList); i++ {
				if model.OrderGoodsList[i].GoodsID != cr.OrderGoodsList[i].GoodsID ||
					model.OrderGoodsList[i].Num != cr.OrderGoodsList[i].Num {
					repeat = false
					break
				}
			}
			if repeat {
				logrus.Infof("存在于订单 %d 重复", model.ID)
				res.FailWithMsg("存在未支付的重复订单，请勿重复下单", c)
				return
			}
		}
	}

	// 2.生成订单号  NO202503182237564323
	no := random.GenerateOrderNumber()

	// 3.算金额
	sort.Slice(myCouponList, func(i, j int) bool {
		return myCouponList[i].CouponModel.Type < myCouponList[j].CouponModel.Type
	})

	for _, info := range myCouponList {
		if info.CouponModel.Type != ctype.CouponGoodsType && price >= info.CouponModel.Threshold {
			price -= info.CouponModel.CouponPrice
			couponPrice += info.CouponModel.CouponPrice
		}
	}
	var payUrl = ""
	err = global.DB.Transaction(func(tx *gorm.DB) error {
		// 7.调支付服务
		payUrl, err = pay_service.Pay(cr.PayType, no, price)
		if err != nil {
			return err
		}
		// 4.创建订单
		var order = models.OrderModel{
			UserID:  claims.UserID,
			AddrID:  cr.AddrID,
			PayType: cr.PayType,
			Price:   price,
			Coupon:  couponPrice,
			No:      no,
			Status:  1,
			PayUrl:  payUrl, /////////
		}
		err = tx.Create(&order).Error
		if err != nil {
			return err
		}
		// 订单商品表
		var goodsOrderList []models.OrderGoodsModel
		for _, info := range cr.OrderGoodsList {
			goodsOrderList = append(goodsOrderList, models.OrderGoodsModel{
				OrderID: order.ID,
				GoodsID: info.GoodsID,
				UserID:  claims.UserID,
				Price:   goodsMap[info.GoodsID].GoodsPrice,
				Num:     info.Num,
				Note:    info.Note,
			})
		}
		err = tx.Create(&goodsOrderList).Error
		if err != nil {
			return err
		}
		// 订单优惠券表
		if len(myCouponList) > 0 {
			var orderCouponList []models.OrderCouponModel
			for _, model := range myCouponList {
				orderCouponList = append(orderCouponList, models.OrderCouponModel{
					OrderID:      order.ID,
					UserID:       claims.UserID,
					UserCouponID: model.ID,
				})
			}
			err = tx.Create(&orderCouponList).Error
			if err != nil {
				return err
			}
			// 5.锁优惠券
			err = tx.Model(&myCouponList).Update("status", ctype.CouponStatusLock).Error
			if err != nil {
				return err
			}
		}

		// 6.改购物车状态
		if len(cr.CarIDList) > 0 {
			var carList []models.CarModel
			tx.Find(&carList, "id in ? and user_id = ? and status = 0", cr.CarIDList, claims.UserID)
			err = tx.Model(&carList).Update("status", 2).Error
			if err != nil {
				return err
			}
		}
		// 预扣库存
		for _, goodsModel := range goodsList {
			if goodsModel.Inventory == nil {
				continue
			}
			tx.Model(&goodsModel).Update("inventory", gorm.Expr("inventory - ?", orderGoodsMap[goodsModel.ID].Num))
		}
		return nil
	})
	if err != nil {
		logrus.Errorf("订单创建失败 %s", err)
		res.FailWithMsg("订单创建失败", c)
		return
	}
	data := OrderPayResponse{
		No:     no,
		PayUrl: payUrl,
		Price:  price,
	}

	//加入延时队列
	redis_delay.AddOrderDelay(data.No)
	res.OkWithData(data, c)
}
