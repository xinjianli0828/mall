package sec_kill_api

import (
	"context"
	"encoding/json"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/redis_ser"
	"mall/utils/res"
)

type SecKillDetailRequest struct {
	Key string `json:"key" binding:"required"` // 购买凭证
}

type SecKillDetailResponse struct {
	models.SecKillInfo
}

func (SecKillApi) SecKillDetailView(c *gin.Context) {
	cr := middleware.GetBind[SecKillDetailRequest](c)

	val := global.Redis.Get(context.Background(), "sec:pz_uid:"+cr.Key).Val()
	if val == "" {
		res.FailWithMsg("购买凭证已过期", c)
		return
	}

	var info redis_ser.PZInfo
	err := json.Unmarshal([]byte(val), &info)
	if err != nil {
		res.FailWithMsg("json解析失败", c)
		return
	}

	res.OkWithData(SecKillDetailResponse{SecKillInfo: info.GoodsInfo}, c)

}
