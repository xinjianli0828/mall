package order_api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/redis_ser"
	"mall/utils/res"
	"time"
)

type OrderPayCallbackRequest struct {
	No string `json:"no" binding:"required"`
}

func (OrderApi) OrderPayCallbackView(c *gin.Context) {
	cr := middleware.GetBind[OrderPayCallbackRequest](c)
	var order models.OrderModel
	err := global.DB.Preload("UserCouponList").Take(&order, "no = ?", cr.No).Error
	if err != nil {
		res.FailWithMsg("订单不存在", c)
		return
	}

	if order.Status != 1 {
		res.FailWithMsg("订单状态不是待支付", c)
		return
	}

	err = global.DB.Transaction(func(tx *gorm.DB) error {
		err = tx.Model(&order).Update("status", 2).Error
		if order.PzKey != "" {
			// 秒杀订单支付完成，需要将凭证再次延期
			pzUidKey := fmt.Sprintf("sec:pz_uid:%s", order.PzKey)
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

			global.Redis.Expire(context.Background(), pzUidKey, 1*time.Hour)
			global.Redis.Expire(context.Background(), pzInfo.PZKey, 1*time.Hour)
			return nil
		}
		if err != nil {
			return err
		}
		if len(order.CarIDList) > 0 {
			var carList []models.CarModel
			tx.Find(&carList, "id in ?", order.CarIDList)
			if len(carList) > 0 {
				err = tx.Delete(&carList).Error
				if err != nil {
					return err
				}
			}
		}
		if len(order.UserCouponList) > 0 {
			var userCouponIDList []uint
			for _, model := range order.UserCouponList {
				userCouponIDList = append(userCouponIDList, model.UserCouponID)
			}
			var userCouponList []models.UserCouponModel
			tx.Find(&userCouponList, "id in ?", userCouponIDList)
			if len(userCouponList) > 0 {
				err = tx.Delete(&userCouponList).Error
				if err != nil {
					return err
				}
			}

			// 普通商品购买完成，销量+1
			for _, orderGoodsModel := range order.OrderGoodsList {
				goodsModel := orderGoodsModel.GoodsModel
				tx.Model(&goodsModel).Update("sales_num", gorm.Expr("sales_num + ?", orderGoodsModel.Num))
			}
		}
		return nil
	})
	if err != nil {
		res.FailWithMsg("订单支付失败", c)
		return
	}
	// 如果他有购物车，那就把它购物车里面的东西清空
	// 如果这个订单有使用优惠券，那就把用户的优惠券状态修改
	res.OkWithMsg("订单支付成功", c)
}
