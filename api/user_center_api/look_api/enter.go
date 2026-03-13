package look_api

import (
	"fmt"
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
)

type LookApi struct {
}

type LookGoodsRequest struct {
	GoodsID uint `json:"goodsID"`
}

func (LookApi) LookGoodsView(c *gin.Context) {
	cr := middleware.GetBind[LookGoodsRequest](c)
	//判断商品是否存在
	var goods models.GoodsModel
	err := global.DB.Take(&goods, cr.GoodsID).Error
	if err != nil {
		res.FailWithMsg("商品不存在", c)
		return
	}

	claims := middleware.GetAuth(c)

	var model models.LookGoodsModel
	err = global.DB.Take(&model, "user_id = ? and goods_id = ? and date(created_at) = date(now())", claims.UserID, cr.GoodsID).Error
	if err == nil {
		res.OkWithMsg("ok", c)
		return
	}

	global.DB.Create(&models.LookGoodsModel{
		GoodsTitle: goods.Title,
		UserID:     claims.UserID,
		GoodsID:    cr.GoodsID,
	})

	res.OkWithMsg("商品浏览成功", c)

}

type LookGoodsListResponse struct {
	models.LookGoodsModel
	Cover    string `json:"cover"`
	Title    string `json:"title"`
	Price    int    `json:"price"`
	SalesNum int    `json:"salesNum"` // 销量

}

func (LookApi) LookGoodsListView(c *gin.Context) {
	var cr = middleware.GetBind[models.PageInfo](c)

	claims := middleware.GetAuth(c)

	_list, count, _ := common.QueryList(models.LookGoodsModel{
		UserID: claims.UserID,
	}, common.QueryOption{
		PageInfo: cr,
		Preloads: []string{"GoodsModel"},
		Likes:    []string{"goods_title"},
	})
	var list = make([]LookGoodsListResponse, 0)
	for _, model := range _list {
		list = append(list, LookGoodsListResponse{
			LookGoodsModel: model,
			Cover:          model.GoodsModel.Images[0],
			Title:          model.GoodsModel.Title,
			Price:          model.GoodsModel.Price,
			SalesNum:       model.GoodsModel.SalesNum,
		})
	}
	res.OkWithList(list, count, c)
}

func (LookApi) LookRemoveView(c *gin.Context) {
	cr := middleware.GetBind[models.IDListRequest](c)

	claims := middleware.GetAuth(c)
	var list []models.LookGoodsModel
	global.DB.Find(&list, "user_id = ? and id in ?", claims.UserID, cr.IDList)
	if len(list) > 0 {
		global.DB.Delete(&list)
	}
	msg := fmt.Sprintf("浏览信息删除成功，共删除%d个", len(list))

	res.OkWithMsg(msg, c)

}
