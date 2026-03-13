package coupon_api

import (
	"github.com/gin-gonic/gin"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

func (CouponApi) CouponListView(c *gin.Context) {
	var cr = middleware.GetBind[models.PageInfo](c)

	list, count, _ := common.QueryList(models.CouponModel{}, common.QueryOption{
		PageInfo: cr,
	})
	res.OkWithList(list, count, c)

}
