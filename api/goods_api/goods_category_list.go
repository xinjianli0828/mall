package goods_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/models"
	"mall/models/ctype"
	"mall/utils/res"
)

func (GoodsApi) GoodsCategoryListView(c *gin.Context) {
	var list []models.LabelResponse[string]
	global.DB.Model(models.GoodsModel{}).
		Where("status = ? and category <> ''", ctype.GoodsStatusTop).
		Group("category").
		Select("category as label", "category as value").
		Scan(&list)
	res.OkWithData(list, c)

}
