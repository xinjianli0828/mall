package models

import "time"

type SecKillModel struct {
	Model
	GoodsID    uint       `json:"goodsID"`
	GoodsModel GoodsModel `gorm:"foreignKey:GoodsID" json:"-"`
	KillPrice  int        `json:"killPrice"` // 秒杀价格 单位分
	StartTime  time.Time  `json:"startTime"` // 秒杀开始时间
	EndTime    time.Time  `json:"endTime"`   // 秒杀结束时间
}
