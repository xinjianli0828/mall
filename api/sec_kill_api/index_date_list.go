package sec_kill_api

import (
	"context"
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/utils/res"
	"sort"
	"strings"
	"time"
)

type IndexDateListResponse struct {
	Date string `json:"date"`
}

func (SecKillApi) IndexDateListView(c *gin.Context) {
	keys := global.Redis.Keys(context.Background(), "sec:goods:*").Val()
	var data = make([]IndexDateListResponse, 0)
	var dateList []time.Time
	for _, s := range keys {
		_list := strings.Split(s, ":")
		date := _list[len(_list)-1]
		dateObj, err := time.Parse("2006-01-02-15", date)
		if err != nil {
			logrus.Warnf("时间解析失败 %s %s", err, date)
			continue
		}
		dateList = append(dateList, dateObj)
	}
	sort.Slice(dateList, func(i, j int) bool {
		return dateList[i].Unix() < dateList[j].Unix()
	})
	for _, t := range dateList {
		data = append(data, IndexDateListResponse{
			Date: t.Format("2006-01-02 15:00:00"),
		})
	}
	res.OkWithData(data, c)
}
