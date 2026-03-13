package car_api

import (
	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
	"sync"
)

type CarCreateRequest struct {
	GoodsID uint `json:"goodsID" binding:"required"`
	Num     int  `json:"num" binding:"required,min=1,max=10000"`
}

var mutex sync.Mutex

func (CarApi) CarCreateView(c *gin.Context) {
	cr := middleware.GetBind[CarCreateRequest](c)

	user, err := middleware.GetUser(c)
	if err != nil {
		res.FailWithMsg("用户信息不存在", c)
		return
	}

	var goods models.GoodsModel
	err = global.DB.Take(&goods, cr.GoodsID).Error
	if err != nil {
		res.FailWithMsg("商品不存在", c)
		return
	}

	mutex.Lock()
	defer mutex.Unlock()

	//判断库存够不够
	if goods.Inventory != nil && cr.Num > *goods.Inventory {
		res.FailWithMsg("商品库存不足", c)
		return
	}

	// 这个商品本身就在购物车里面
	var car models.CarModel
	err = global.DB.Take(&car, "user_id = ? and goods_id = ?", user.ID, cr.GoodsID).Error
	if err == nil {
		// 加数量
		global.DB.Model(&car).Update("num", gorm.Expr("num + ?", cr.Num))
		res.OkWithMsg("加入购物车成功", c)
		return
	}

	err = global.DB.Create(&models.CarModel{
		UserID:  user.ID,
		GoodsID: cr.GoodsID,
		Price:   goods.Price,
		Num:     cr.Num,
	}).Error
	if err != nil {
		res.FailWithMsg("购物车加入失败", c)
		return
	}
	res.OkWithMsg("购物车加入成功", c)
}
