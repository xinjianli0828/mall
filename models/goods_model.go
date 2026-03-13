package models

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"mall/models/ctype"
)

// GoodsModel 商品
type GoodsModel struct {
	Model
	Title           string                `gorm:"size64" json:"title"`
	VideoPath       *string               `gorm:"size256" json:"videoPath"`                             // 商品视频
	Images          []string              `gorm:"type:longtext;serializer:json" json:"images"`          // 商品图片
	Price           int                   `json:"price" `                                               //单位分
	Inventory       *int                  `json:"inventory"`                                            //库存 没写就是无限库存
	Category        string                `json:"category"`                                             //商品分类
	Abstract        string                `json:"abstract"`                                             //商品简介
	GoodsConfigList []GoodsConfig         `gorm:"type:longtext;serializer:json" json:"goodsConfigList"` //商品高级配置
	Status          ctype.GoodsStatusType `json:"status"`                                               //商品状态
	LookCount       int                   `json:"lookCount"`                                            //浏览量
	CommentCount    int                   `json:"commentCount"`                                         //评论量
	SalesNum        int                   `json:"salesNum"`                                             //销量
}

// GoodsConfig 高级配置
type GoodsConfig struct {
	Title   string           `json:"title"` // 描述
	SubList []GoodsSubConfig `json:"subList"`
}

// GoodsSubConfig 具体配置
type GoodsSubConfig struct {
	Title string `json:"title"` // 描述
	Image string `json:"image"` // 图片
}

func (g GoodsModel) BeforeDelete(tx *gorm.DB) error {
	// 把关联的秒杀删掉
	var secKillList []SecKillModel
	tx.Find(&secKillList, "goods_id = ?", g.ID).Delete(&secKillList)
	logrus.Infof("关联秒杀 %d 个", len(secKillList))
	// 把关联的商品优惠券删掉
	var couponList []CouponModel
	tx.Find(&couponList, "goods_id = ?", g.ID).Delete(&couponList)
	logrus.Infof("关联商品优惠券 %d 个", len(couponList))
	// 购物车
	var carList []CarModel
	tx.Find(&carList, "goods_id = ?", g.ID).Delete(&carList)
	logrus.Infof("关联购物车商品 %d 个", len(carList))
	return nil
}
