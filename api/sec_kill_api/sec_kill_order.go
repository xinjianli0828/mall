package sec_kill_api

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/redis_ser"
	"mall/service/redis_ser/redis_delay"
	"mall/utils/pay_service"
	"mall/utils/random"
	"mall/utils/res"
	"sync"
	"time"
)

type SecKillOrderRequest struct {
	Key     string `json:"key" binding:"required"`
	AddrID  uint   `json:"addrID" binding:"required"`
	PayType int8   `json:"payType" binding:"required"`
	Note    string `json:"note"`
}
type SecKillOrderResponse struct {
	No     string `json:"no"`
	PayUrl string `json:"payUrl"`
	Price  int    `json:"price"`
}

var orderLock = sync.Mutex{}

func (SecKillApi) SecKillOrderView(c *gin.Context) {
	cr := middleware.GetBind[SecKillOrderRequest](c)

	val := global.Redis.Get(context.Background(), "sec:pz_uid:"+cr.Key).Val()
	if val == "" {
		res.FailWithMsg("购买凭证已过期", c)
		return
	}

	var pzInfo redis_ser.PZInfo
	err := json.Unmarshal([]byte(val), &pzInfo)
	if err != nil {
		res.FailWithMsg("json解析失败", c)
		return
	}

	orderLock.Lock()
	defer orderLock.Unlock()
	claims := middleware.GetAuth(c)
	info := pzInfo.GoodsInfo
	var order models.OrderModel
	err = global.DB.Take(&order, "user_id = ? and pz_key = ?", claims.UserID, cr.Key).Error
	if err == nil {
		res.FailWithMsg("请勿重复下单", c)
		return
	}

	no := random.GenerateOrderNumber()
	price := info.KillPrice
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
			Coupon:  info.Price - info.KillPrice,
			No:      no,
			Status:  1,
			PzKey:   cr.Key,
			PayUrl:  payUrl,
			//CarIDList: cr.CarIDList,
		}
		err = tx.Create(&order).Error
		if err != nil {
			return err
		}
		// 订单商品表
		var goodsOrder = models.OrderGoodsModel{
			OrderID: order.ID,
			GoodsID: info.GoodsID,
			UserID:  claims.UserID,
			Price:   price,
			Num:     1,
			Note:    cr.Note,
		}

		err = tx.Create(&goodsOrder).Error
		return err
	})
	if err != nil {
		logrus.Errorf("订单创建失败 %s", err)
		res.FailWithMsg("订单创建失败", c)
		return
	}
	data := SecKillOrderResponse{
		No:     no,
		PayUrl: payUrl,
		Price:  price,
	}

	// 加入到延时队列里面
	redis_delay.AddOrderDelay(data.No)
	// 把凭证的过期时间设置长一点
	global.Redis.Expire(context.Background(), pzInfo.PZKey, 20*time.Minute)
	global.Redis.Expire(context.Background(), "sec:pz_uid:"+cr.Key, 20*time.Minute)

	res.OkWithData(data, c)

}
