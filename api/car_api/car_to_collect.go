package car_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
	"mall/utils/set"
)

func (CarApi) CarToCollectView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)

	claims := middleware.GetAuth(c)
	var list []models.CarModel
	var goodsIDList []uint
	global.DB.Find(&list, "user_id = ? and id in ?", claims.UserID, cr.IDList).Select("goods_id").Scan(&goodsIDList)
	if len(list) > 0 {
		//fmt.Println(goodsIDList) // 1，3
		// 算出在收藏里面的id列表  1，2
		var collectIDList []uint
		global.DB.Model(models.CollectModel{}).Where("user_id = ?", claims.UserID).Select("goods_id").Scan(&collectIDList)
		addCollectIDList := set.DiffArray(goodsIDList, collectIDList)
		var goodsList []models.GoodsModel
		global.DB.Find(&goodsList, "id in ?", addCollectIDList)
		var addCollectList []models.CollectModel
		for _, model := range goodsList {
			addCollectList = append(addCollectList, models.CollectModel{
				UserID:     claims.UserID,
				GoodsID:    model.ID,
				GoodsTitle: model.Title,
			})
		}
		if len(addCollectList) > 0 {
			global.DB.Create(&addCollectList)
		}
		global.DB.Delete(&list)
	}
	msg := fmt.Sprintf("移入收藏成功，共%d个", len(list))

	res.OkWithMsg(msg, c)

}
