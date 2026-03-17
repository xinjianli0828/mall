package sec_kill_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
	"time"
)

type CreateRequest struct {
	GoodsID       uint   `json:"goodsID" binding:"required"`
	KillPrice     int    `json:"killPrice" binding:"required"`     // 秒杀价
	KillInventory int    `json:"killInventory" binding:"required"` // 库存
	StartTime     string `json:"startTime" binding:"required"`     // 2006-01-02T15:00:00Z07:00
}

func (SecKillApi) CreateView(c *gin.Context) {
	cr := middleware.GetBind[CreateRequest](c)

	var goods models.GoodsModel
	err := global.DB.Take(&goods, "id = ? and status =?", cr.GoodsID, ctype.GoodsStatusTop).Error
	if err != nil {
		res.FailWithMsg("商品不存在", c)
		return
	}
	startTime, err := time.Parse("2006-01-02T15:00:00Z07:00", cr.StartTime)
	if err != nil {
		res.FailWithMsg("开始时间格式错误", c)
		return
	}

	// 开始时间+1h 不能小于当前我的时间
	subHours := startTime.Sub(time.Now()).Hours()
	if subHours < -1 {
		res.FailWithMsg("开始时间小于当前时间", c)
		return
	}
	//开始时间不能大于当前时间7天
	if subHours > 7*24 {
		res.FailWithMsg("开始时间不能大于当前时间7天", c)
		return
	}

	endTime := startTime.Add(1 * time.Hour)
	//1. 同一个时间节点下，秒杀商品不能重复
	var model models.SecKillModel
	err = global.DB.Take(&model, "goods_id = ? and start_time = ?", cr.GoodsID, startTime).Error
	if err == nil {
		res.FailWithMsg("同一个小时内，商品不能重复添加", c)
		return
	}
	//2. 开始时间是整小时，并且开始时间可以大于当前时间
	//3. 库存数量不能大于商品本身的库存
	if goods.Inventory != nil {
		if cr.KillInventory > *goods.Inventory {
			res.FailWithMsg("秒杀库存不能大于商品库存", c)
			return
		}
	}
	//4. 价格不能大于等于商品本身的价格
	if cr.KillPrice >= goods.Price {
		res.FailWithMsg("秒杀金额不能大于等于商品金额", c)
		return
	}

	err = global.DB.Create(&models.SecKillModel{
		GoodsID:       cr.GoodsID,
		KillPrice:     cr.KillPrice,
		KillInventory: cr.KillInventory,
		StartTime:     startTime,
		EndTime:       endTime,
	}).Error
	if err != nil {
		res.FailWithMsg("秒杀商品添加失败", c)
		return
	}
	res.OkWithMsg("秒杀商品添加成功", c)

}
