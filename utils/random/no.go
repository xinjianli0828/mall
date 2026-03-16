package random

import (
	"fmt"
	"math/rand"
	"time"
)

func GenerateOrderNumber() string {
	//获取当前日期作为订单号的一部分
	currentTime := time.Now().Format("20060102150405")
	//生成随机数作为订单号的一部分
	time.Sleep(time.Nanosecond)
	rand.Seed(time.Now().UnixNano())
	randomPart := fmt.Sprintf("%06d", rand.Intn(1000000))
	// 构建订单号
	orderNumber := "NO:" + currentTime + randomPart
	return orderNumber
}
