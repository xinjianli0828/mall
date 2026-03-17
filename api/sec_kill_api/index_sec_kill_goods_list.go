package sec_kill_api

import (
	"context"
	"encoding/json"
	"fmt"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type IndexSecKillGoodsListRequest struct {
	Date string `form:"date" binding:"required"` // 2006-01-02-15
}

type IndexSecKillGoodsListResponse struct {
	models.SecKillInfo
}

func (SecKillApi) IndexSecKillGoodsListView(c *gin.Context) {
	cr := middleware.GetBind[IndexSecKillGoodsListRequest](c)

	key := fmt.Sprintf("sec:goods:%s", cr.Date)
	var list = make([]IndexSecKillGoodsListResponse, 0)
	infoMap := global.Redis.HGetAll(context.Background(), key).Val()
	for _, s2 := range infoMap {
		var info models.SecKillInfo
		err := json.Unmarshal([]byte(s2), &info)
		if err != nil {
			logrus.Warnf("json解析失败 %s %s", err, s2)
			continue
		}
		list = append(list, IndexSecKillGoodsListResponse{
			SecKillInfo: info,
		})
	}
	res.OkWithData(list, c)
}
