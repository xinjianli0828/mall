package coupon_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/models/ctype"
	"mall/service/common"
	"mall/utils/jwts"
	"mall/utils/res"
)

type CouponUserAcceptableListResponse struct {
	models.Model
	Title       string           `json:"title"`
	Type        ctype.CouponType `json:"type"`
	CouponPrice int              `json:"couponPrice"` // 能够优惠的金额
	Threshold   int              `json:"threshold"`   // 使用门槛
	Validity    int              `json:"validity"`    // 时效，领取之日开始算 单位小时
	IsReceive   bool             `json:"isReceive"`
}

// CouponUserAcceptableListView 用户可领取的优惠券列表
func (CouponApi) CouponUserAcceptableListView(c *gin.Context) {
	var cr = middleware.GetBind[models.PageInfo](c)

	query := global.DB.Where("`type` in ?", []ctype.CouponType{
		ctype.CouponFestivalType,
		ctype.CouponNewUserType,
		ctype.CouponGoodsType,
		ctype.CouponGeneralType,
	})

	query = query.Where("num <> receive")

	_list, count, _ := common.QueryList(models.CouponModel{}, common.QueryOption{
		PageInfo: cr,
		Where:    query,
	})
	claims, err := jwts.CheckToken(c.GetHeader("token"))
	var receiveMap = map[uint]bool{}
	if err == nil && claims != nil {
		// 用户登录了
		// 查这个用户领取过的优惠券id列表
		var userCouponList []models.UserCouponModel
		global.DB.Find(&userCouponList, "user_id = ?", claims.UserID)
		for _, model := range userCouponList {
			receiveMap[model.CouponID] = true
		}
	}
	var list = make([]CouponUserAcceptableListResponse, 0)
	for _, model := range _list {
		list = append(list, CouponUserAcceptableListResponse{
			Model:       model.Model,
			Title:       model.Title,
			Type:        model.Type,
			CouponPrice: model.CouponPrice,
			Threshold:   model.Threshold,
			Validity:    model.Validity,
			IsReceive:   receiveMap[model.ID],
		})
	}
	res.OkWithList(list, count, c)
}
