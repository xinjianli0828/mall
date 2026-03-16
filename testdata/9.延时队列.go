package main

import (
	"context"
	"fmt"
	"github.com/redis/go-redis/v9"
	"mall/core"
	"mall/flags"
	"mall/global"
	"time"
)

func main() {
	core.InitLogger()
	flags.Parse()
	global.Config = core.ReadConfig()
	global.Redis = core.InitRedis()
	ctx := context.Background()
	queue := "delay_order_queue"
	global.Redis.ZAdd(ctx, queue, redis.Z{
		Member: "No1101",
		Score:  float64(time.Now().Add(5 * time.Second).Unix()), // 100秒后执行
	})
	for {
		val, err := global.Redis.ZRangeByScore(ctx, queue, &redis.ZRangeBy{
			Min: "0",
			Max: fmt.Sprintf("%d", time.Now().Unix()),
		}).Result()
		fmt.Println(val, err)
		time.Sleep(1 * time.Second)
	}

}
