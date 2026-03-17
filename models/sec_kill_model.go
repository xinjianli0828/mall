package models

import (
	"context"
	"encoding/json"
	"fmt"
	"gorm.io/gorm"
	"mall/global"
	"time"
)

type SecKillModel struct {
	Model
	GoodsID       uint       `json:"goodsID"`
	GoodsModel    GoodsModel `gorm:"foreignKey:GoodsID" json:"-"`
	KillPrice     int        `json:"killPrice"`     // 秒杀价
	KillInventory int        `json:"killInventory"` // 库存
	BuyNum        int        `json:"buyNum"`        // 购买数量
	StartTime     time.Time  `json:"startTime"`
	EndTime       time.Time  `json:"endTime"`
}
type SecKillInfo struct {
	GoodsID       uint      `json:"goodsID"`
	Title         string    `json:"title"`
	Cover         string    `json:"cover"`
	Price         int       `json:"price"`
	KillPrice     int       `json:"killPrice"`     // 秒杀价
	KillInventory int       `json:"killInventory"` // 库存
	BuyNum        int       `json:"buyNum"`        // 购买数量
	StartTime     time.Time `json:"startTime"`
	EndTime       time.Time `json:"endTime"`
}

func (s *SecKillModel) GetSecKillInfo() SecKillInfo {
	return SecKillInfo{
		GoodsID:       s.GoodsID,
		Title:         s.GoodsModel.Title,
		Cover:         s.GoodsModel.GetCover(),
		Price:         s.GoodsModel.Price,
		KillPrice:     s.KillPrice,
		KillInventory: s.KillInventory,
		BuyNum:        s.BuyNum,
		StartTime:     s.StartTime,
		EndTime:       s.EndTime,
	}
}

func (s *SecKillModel) Key() string {
	return fmt.Sprintf("sec:goods:%s", s.StartTime.Format("2006-01-02-15"))
}

func (s *SecKillModel) AfterCreate(tx *gorm.DB) error {
	field := fmt.Sprintf("%d", s.GoodsID)
	byteData, _ := json.Marshal(s.GetSecKillInfo())
	global.Redis.HSetNX(context.Background(), s.Key(), field, string(byteData))
	global.Redis.ExpireAt(context.Background(), s.Key(), s.EndTime.Add(2*time.Hour))
	return nil
}
func (s *SecKillModel) AfterDelete(tx *gorm.DB) error {
	field := fmt.Sprintf("%d", s.GoodsID)
	global.Redis.HDel(context.Background(), s.Key(), field)
	return nil
}
