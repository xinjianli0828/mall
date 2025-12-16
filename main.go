package main

import (
	"mall/core"
	"mall/flags"
	"mall/global"
	"mall/routers"
	"mall/service/cron_ser"
)

func main() {
	core.InitLogger()
	flags.Parse()
	global.Config = core.ReadConfig()
	global.DB = core.InitGorm()
	global.Redis = core.InitRedis()

	flags.Run()

	// 定时任务
	cron_ser.CronInit()

	routers.Run()
}
