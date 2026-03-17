package main

import (
	"context"
	"fmt"
	"github.com/zhenghaoz/gorse/client"
)

var gorse *client.GorseClient

func init() {
	gorse = client.NewGorseClient("http://192.168.80.3:8088", "")

}

// 初始化数据
func initData() {
	ctx := context.Background()
	gorse.InsertUser(ctx, client.User{
		UserId: "fengfeng",
		Labels: []string{"go"},
	})
	gorse.InsertUser(ctx, client.User{
		UserId: "lisi",
		Labels: []string{"go"},
	})
	gorse.InsertUser(ctx, client.User{
		UserId: "zhangsan",
		Labels: []string{"go"},
	})

	gorse.InsertItem(ctx, client.Item{ItemId: "1", Comment: "活着", Timestamp: "2025-03-11 12:10:22"})
	gorse.InsertItem(ctx, client.Item{ItemId: "2", Comment: "围城", Timestamp: "2025-03-11 12:10:22"})
	gorse.InsertItem(ctx, client.Item{ItemId: "3", Comment: "python", Timestamp: "2025-03-11 12:10:22"})

	gorse.InsertFeedback(ctx, []client.Feedback{
		{FeedbackType: "like", UserId: "fengfeng", ItemId: "1", Timestamp: "2025-03-11 13:10:22"},
		{FeedbackType: "like", UserId: "lisi", ItemId: "2", Timestamp: "2025-03-11 13:10:22"},
		{FeedbackType: "like", UserId: "lisi", ItemId: "3", Timestamp: "2025-03-11 13:10:22"},
		{FeedbackType: "like", UserId: "zhangsan", ItemId: "3", Timestamp: "2025-03-11 13:10:22"},
	})

}

func main() {
	initData()
	ctx := context.Background()
	fmt.Println(gorse.GetRecommend(ctx, "zhangsan", "", 10))
}
