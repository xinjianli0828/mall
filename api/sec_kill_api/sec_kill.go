package sec_kill_api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	uuid2 "github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/redis_ser"
	"mall/utils/res"
	"sync"
	"time"
)

type SecKillRequest struct {
	Date    string `json:"date" binding:"required"`
	GoodsID uint   `json:"goodsID" binding:"required"`
}
type SecKillResponse struct {
	Key     string `json:"key"` // 购买凭证
	Date    string `json:"date"`
	GoodsID uint   `json:"goodsID"`
}

var lock = sync.Mutex{}

func (SecKillApi) SecKillView(c *gin.Context) {
	cr := middleware.GetBind[SecKillRequest](c)
	//1. 校验时间是否合法
	date, err := time.Parse("2006-01-02-15", cr.Date)
	if err != nil {
		res.FailWithMsg("时间格式错误", c)
		return
	}
	date = date.Local().Add(-8 * time.Hour)
	// 现在的时间一定是大于传进来的时间的
	subHours := time.Now().Sub(date).Hours()
	if subHours < 0 {
		res.FailWithMsg("秒杀未开始", c)
		return
	}
	if subHours >= 1 {
		res.FailWithMsg("秒杀已结束", c)
		return
	}
	lock.Lock()
	defer lock.Unlock()

	key := fmt.Sprintf("sec:goods:%s", cr.Date)

	//2. 校验库存
	field := fmt.Sprintf("%d", cr.GoodsID)
	result, err := global.Redis.HGet(context.Background(), key, field).Result()
	if err != nil {
		res.FailWithMsg("秒杀商品不存在", c)
		return
	}
	var info models.SecKillInfo
	err = json.Unmarshal([]byte(result), &info)
	if err != nil {
		res.FailWithMsg("解析失败", c)
		return
	}
	if info.BuyNum >= info.KillInventory {
		res.FailWithMsg("商品已售罄", c)
		return
	}

	claims := middleware.GetAuth(c)

	//3. 重复校验
	pzKey := fmt.Sprintf("sec:pz:%s:%d:%d", cr.Date, cr.GoodsID, claims.UserID)
	_uid := global.Redis.Get(context.Background(), pzKey).Val()
	if _uid != "" {
		res.FailWithMsg("同一时间，同一商品，不能重复秒杀", c)
		return
	}

	//4. 预扣库存机制
	info.BuyNum++
	byteData, _ := json.Marshal(info)
	global.Redis.HSet(context.Background(), key, field, string(byteData))

	//5. 生成购买凭证
	uuid, _ := uuid2.NewUUID()
	uid := uuid.String()

	// 6.记录购买凭证
	global.Redis.Set(context.Background(), pzKey, uid, 3*time.Minute)
	PZInfoByteData, _ := json.Marshal(redis_ser.PZInfo{
		PZKey:     pzKey,
		GoodsInfo: info,
	})
	global.Redis.Set(context.Background(), "sec:pz_uid:"+uid, string(PZInfoByteData), 3*time.Minute)
	go func(pzKey string, key string, field string) {
		time.Sleep(3 * time.Minute)
		_uid = global.Redis.Get(context.Background(), pzKey).Val()
		if _uid == "" {
			// 已经过期了
			result, err = global.Redis.HGet(context.Background(), key, field).Result()
			if err != nil {
				return
			}
			var info models.SecKillInfo
			err = json.Unmarshal([]byte(result), &info)
			if err != nil {
				return
			}
			info.BuyNum--
			byteData, _ = json.Marshal(info)
			global.Redis.HSet(context.Background(), key, field, string(byteData))
			logrus.Warnf("用户未购买 pz %s", pzKey)
		}
	}(pzKey, key, field)

	res.OkWithData(SecKillResponse{Key: uid, Date: cr.Date, GoodsID: cr.GoodsID}, c)
}
