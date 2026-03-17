package redis_delay

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"mall/global"
	"mall/models"
	"mall/models/ctype"
	"mall/service/redis_ser"
	"strings"
	"sync"
	"time"
)

const queue = "delay_order_queue"

func AddOrderDelay(no string) {
	global.Redis.ZAdd(context.Background(), queue, redis.Z{
		Member: no,
		Score:  float64(time.Now().Add(5 * time.Minute).Unix()), // 100秒后执行
	})
}

func PollOderDelay() {
	for {
		val, _ := global.Redis.ZRangeByScore(context.Background(), queue, &redis.ZRangeBy{
			Min: "0",
			Max: fmt.Sprintf("%d", time.Now().Unix()),
		}).Result()
		for _, no := range val {
			OrderDelay(no)
			global.Redis.ZRem(context.Background(), queue, no)
		}

		time.Sleep(1 * time.Second)
	}
}

var lock sync.Mutex

func OrderDelay(no string) {
	fmt.Println(2)
	logrus.Warnf("%s 订单超时", no)
	var model models.OrderModel
	err := global.DB.Preload("UserCouponList").Preload("OrderGoodsList").Take(&model, "no = ?", no).Error
	if err != nil {
		logrus.Warnf("%s 订单不存在", no)
		return
	}
	// 判断这个订单是不是还没有支付
	if model.Status != 1 {
		return
	}
	// 订单超时了
	// 先改订单状态
	// 如果有购物车，把之前在购物车的状态改回去
	// 如果有优惠券，把我的优惠券归还

	lock.Lock()
	defer lock.Unlock()
	err = global.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Model(&model).Update("status", 7).Error
		if err != nil {
			return err
		}
		if model.PzKey != "" {
			// 如果是秒杀的订单，订单过期，需要将购买数-1
			pzUidKey := fmt.Sprintf("sec:pz_uid:%s", model.PzKey)
			val := global.Redis.Get(context.Background(), pzUidKey).Val()
			if val == "" {
				logrus.Warnf("秒杀商品已过期")
				return nil
			}
			var pzInfo redis_ser.PZInfo
			err = json.Unmarshal([]byte(val), &pzInfo)
			if err != nil {
				logrus.Warnf("解析失败 %s %s", err, val)
				return nil
			}
			_list := strings.Split(pzInfo.PZKey, ":")
			date := _list[2]
			field := _list[3]
			hashKey := fmt.Sprintf("sec:goods:%s", date)
			val = global.Redis.HGet(context.Background(), hashKey, field).Val()
			if val == "" {
				logrus.Warnf("秒杀商品已过期")
				return nil
			}
			var info models.SecKillInfo
			err = json.Unmarshal([]byte(val), &info)
			if err != nil {
				logrus.Warnf("解析失败 %s %s", err, val)
				return nil
			}
			info.BuyNum--
			byteData, _ := json.Marshal(info)
			global.Redis.HSet(context.Background(), hashKey, field, string(byteData))
			// 把上面的那个key给失效掉
			global.Redis.Del(context.Background(), pzUidKey, pzInfo.PZKey)
			return nil
		}

		for _, OrderGoodsModel := range model.OrderGoodsList {
			goodsModel := OrderGoodsModel.GoodsModel
			if goodsModel.Inventory == nil {
				continue
			}
			tx.Model(&goodsModel).Update("inventory", gorm.Expr("inventory + ?", OrderGoodsModel.Num))
		}

		var carList []models.CarModel
		tx.Find(&carList, "id in ?", model.CarIDList)
		if len(carList) > 0 {
			err = tx.Model(&carList).Update("status", 0).Error
			if err != nil {
				return err
			}
		}
		var userCoupon []models.UserCouponModel
		var userCouponIDList []uint
		for _, couponModel := range model.UserCouponList {
			userCouponIDList = append(userCouponIDList, couponModel.UserCouponID)
		}
		tx.Find(&userCoupon, "id in ?", userCouponIDList)
		if len(userCoupon) > 0 {
			err = tx.Model(&userCoupon).Update("status", ctype.CouponStatusNotUsed).Error
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		logrus.Errorf("订单状态移除 %s", err)
	}
}
