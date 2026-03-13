package coupon_api

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/service/common"
	"mall/utils/res"
	"time"
)

type UserCouponListResponse struct {
	models.Model
	Title       string             `json:"title"`
	Type        ctype.CouponType   `json:"type"`
	CouponPrice int                `json:"couponPrice"` // 能够优惠的金额
	Threshold   int                `json:"threshold"`   // 使用门槛
	Validity    int                `json:"validity"`    // 时效，领取之日开始算 单位小时
	Status      ctype.CouponStatus `json:"status"`      // 状态
	CouponID    uint               `json:"couponID"`
}

type UserCouponListRequest struct {
	models.PageInfo
	Status ctype.CouponStatus `form:"status"` // 状态
}

func (CouponApi) UserCouponListView(c *gin.Context) {
	var cr = middleware.GetBind[UserCouponListRequest](c)
	claims := middleware.GetAuth(c)
	_list, count, _ := common.QueryList(models.UserCouponModel{
		Status: cr.Status,
		UserID: claims.UserID,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Preloads: []string{"CouponModel"},
	})
	var list = make([]UserCouponListResponse, 0)

	//需要更新状态的的优惠券列表（已经过期但没有更改状态）
	var updateList []models.UserCouponModel

	for _, model := range _list {
		list = append(list, UserCouponListResponse{
			Model:       model.Model,
			Title:       model.CouponModel.Title,
			Type:        model.CouponModel.Type,
			CouponPrice: model.CouponModel.CouponPrice,
			Threshold:   model.CouponModel.Threshold,
			Validity:    model.CouponModel.Validity,
			Status:      model.Status,
			CouponID:    model.CouponID,
		})
		// 判断优惠券是否过期 并且状态没更新
		if model.EndTime.Sub(time.Now()) < 0 && model.Status != ctype.CouponStatusExpire {
			updateList = append(updateList, model)
			logrus.Infof("优惠券 %d 已过期", model.ID)
		}
	}
	if len(updateList) > 0 {
		global.DB.Model(&updateList).Update("status", ctype.CouponStatusExpire)
	}

	res.OkWithList(list, count, c)
}
