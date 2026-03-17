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
	core.InitIP()
	global.Config = core.ReadConfig()
	global.DB = core.InitGorm()
	global.Redis = core.InitRedis()

	flags.Run()

	// 定时任务
	cron_ser.CronInit()
	//开启延时队列
	go redis_delay.PollOderDelay()

	routers.Run()

}
