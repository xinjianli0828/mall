package data_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/models"
	"mall/utils/res"
	"time"
)

type UserLoginTrendResponse struct {
	DateList  []string `json:"dateList"`
	LoginList []int    `json:"loginList"`
	SignList  []int    `json:"signList"`
}

func (DataApi) UserLoginTrendView(c *gin.Context) {
	now := time.Now()
	endTime := now.Format("2006-01-02") + " 59:59:59"
	startTime := now.AddDate(0, 0, -6).Format("2006-01-02") + "00:00:00"

	var data UserLoginTrendResponse
	var userLoginList []models.UserLoginModel
	global.DB.Find(&userLoginList, "created_at <= ? and created_at >= ?", endTime, startTime)

	var loginMap = map[string]int{}
	for _, model := range userLoginList {
		date := model.CreatedAt.Format("2006-01-02")
		count, ok := loginMap[date]
		if ok {
			count++
			loginMap[date] = count
		} else {
			loginMap[date] = 1
		}
	}

	var userSignList []models.UserModel
	global.DB.Find(&userSignList, "created_at <= ? and created_at >= ?", endTime, startTime)

	var signMap = map[string]int{}
	for _, model := range userSignList {
		date := model.CreatedAt.Format("2006-01-02")
		count, ok := signMap[date]
		if ok {
			count++
			signMap[date] = count
		} else {
			signMap[date] = 1
		}
	}

	for i := 6; i >= 0; i-- {
		date := now.AddDate(0, 0, -i).Format("2006-01-02")
		data.DateList = append(data.DateList, date)
		data.LoginList = append(data.LoginList, loginMap[date])
		data.SignList = append(data.SignList, signMap[date])

	}
	res.OkWithData(data, c)
}
