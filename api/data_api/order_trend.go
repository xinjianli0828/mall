package data_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/models"
	"mall/utils/res"
	"time"
)

type OrderTrendResponse struct {
	DateList  []string `json:"dateList"`
	CountList []int    `json:"countList"`
}

func (DataApi) OrderTrendView(c *gin.Context) {
	now := time.Now()
	endTime := now.Format("2006-01-02") + " 59:59:59"
	startTime := now.AddDate(0, 0, -6).Format("2006-01-02") + "00:00:00"

	var data OrderTrendResponse
	var orderList []models.OrderModel
	global.DB.Find(&orderList, "created_at <= ? and created_at >= ? and status not in ?", endTime, startTime, []int8{1, 6, 7})

	var countMap = map[string]int{}
	for _, model := range orderList {
		date := model.CreatedAt.Format("2006-01-02")
		count, ok := countMap[date]
		if ok {
			count++
			countMap[date] = count
		} else {
			countMap[date] = 1
		}
	}

	for i := 6; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		data.DateList = append(data.DateList, date)
		data.CountList = append(data.CountList, countMap[date])

	}
	res.OkWithData(data, c)
}
