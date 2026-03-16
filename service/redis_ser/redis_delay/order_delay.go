package redis_delay

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"mall/global"
	"mall/models"
	"mall/models/ctype"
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

func OrderDelay(no string) {
	logrus.Warnf("%s 订单超时", no)
	var model models.OrderModel
	err := global.DB.Preload("UserCouponList").Take(&model, "no = ?", no).Error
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
	err = global.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Model(&model).Update("status", 7).Error
		if err != nil {
			return err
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
