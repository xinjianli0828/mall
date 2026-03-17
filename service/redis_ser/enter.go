package redis_ser

import "mall/models"

type PZInfo struct {
	PZKey     string             `json:"PZKey"`
	GoodsInfo models.SecKillInfo `json:"GoodsInfo"`
}
