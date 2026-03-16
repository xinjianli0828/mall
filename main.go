package main

import (
	"mall/core"
	"mall/flags"
	"mall/global"
	"mall/routers"
	"mall/service/cron_ser"
	"mall/service/redis_ser/redis_delay"
)

func main() {
	core.InitLogger()
	flags.Parse()
	global.Config = core.ReadConfig()
	global.DB = core.InitGorm()
	global.Redis = core.InitRedis()

	flags.Run()
	//开启延时队列
	redis_delay.PollOderDelay()

	// 定时任务
	cron_ser.CronInit()

	routers.Run()
}
