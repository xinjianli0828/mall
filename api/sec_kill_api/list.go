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
	"mall/service/common"
	"mall/utils/res"
	"time"
)

type ListRequest struct {
	models.PageInfo
}

type ListResponse struct {
	models.SecKillInfo
	CreatedAt time.Time `json:"createdAt"`
	ID        uint      `json:"id"`
}

func (SecKillApi) ListView(c *gin.Context) {
	cr := middleware.GetBind[ListRequest](c)

	_list, count, _ := common.QueryList(models.SecKillModel{}, common.QueryOption{
		PageInfo: cr.PageInfo,
	})
	var list = make([]ListResponse, 0)
	for _, model := range _list {
		item := ListResponse{
			CreatedAt: model.CreatedAt,
			ID:        model.ID,
		}
		val, err := global.Redis.HGet(context.Background(), model.Key(), fmt.Sprintf("%d", model.GoodsID)).Result()
		if err != nil {
			logrus.Warnf("不存在 %s", err)
			continue
		}
		var info models.SecKillInfo
		err = json.Unmarshal([]byte(val), &info)
		if err != nil {
			logrus.Warnf("json解析失败 %s %s", err, val)
			continue
		}
		item.SecKillInfo = info
		list = append(list, item)
	}
	res.OkWithList(list, count, c)
}
