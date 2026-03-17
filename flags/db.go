package flags

import (
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/models"
)

func MigrateDB() {
	err := global.DB.AutoMigrate(
		&models.UserModel{},       //用户
		&models.AddrModel{},       //地址
		&models.CouponModel{},     //优惠券
		&models.CollectModel{},    //收藏
		&models.UserCouponModel{}, //用户优惠券
		&models.GoodsModel{},      //商品
		&models.OrderModel{},      //订单
		&models.OrderGoodsModel{}, //订单商品
		&models.LookGoodsModel{},  //浏览记录
		&models.MessageModel{},    //消息
		&models.CommentModel{},    //评论
		&models.SecKillModel{},    //秒杀
		&models.CarModel{},        //购物车
		&models.UserLoginModel{},  //用户登录
	)
	if err != nil {
		logrus.Errorf("表结构迁移失败 %s", err)
		return
	}
	logrus.Infof("表结构迁移成功")
}
