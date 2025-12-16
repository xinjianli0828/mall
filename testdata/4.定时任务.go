package main

import "mall/service/cron_ser"

func main() {
	cron_ser.CronInit()

	select {}
}
