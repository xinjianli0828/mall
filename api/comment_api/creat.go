package comment_api

import (
	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/utils/res"
)

type CommentOrderGoodsRequest struct {
	OrderGoodsID uint     `json:"orderGoodsID" binding:"required"`
	Content      string   `json:"content"`
	Level        int8     `json:"level" binding:"required,min = 1,max = 5" ` // 满意度 1-5
	Images       []string `json:"images"`
}
type CommentCreateRequest struct {
	List []CommentOrderGoodsRequest `json:"list" binding:"required,dive"`
}

func (CommentApi) CommentCreateView(c *gin.Context) {
	cr := middleware.GetBind[CommentCreateRequest](c)
	claims := middleware.GetAuth(c)

	var orderGoodsIDList []uint
	for _, info := range cr.List {
		orderGoodsIDList = append(orderGoodsIDList, info.OrderGoodsID)
	}

	var orderGoodsList []models.OrderGoodsModel
	global.DB.Preload("OrderModel.OrderGoodsList").Find(&orderGoodsList, "id in ? and user_id = ?", orderGoodsIDList, claims.UserID)
	if len(orderGoodsList) == 0 {
		res.FailWithMsg("订单商品不存在", c)
		return
	}
	// 是不是归属于一个订单
	firstOrder := orderGoodsList[0].OrderModel
	var orderGoodsMap = map[uint]models.OrderGoodsModel{}
	for _, model := range orderGoodsList {
		if model.OrderID != firstOrder.ID {
			res.FailWithMsg("订单商品不属于同一个订单", c)
			return
		}
		orderGoodsMap[model.ID] = model
	}

	if firstOrder.Status != 4 {
		res.FailWithMsg("订单状态必须是待评价", c)
		return
	}

	// 重复判断
	var list []models.CommentModel
	global.DB.Find(&list, "order_goods_id in ?", orderGoodsIDList)
	if len(list) > 0 {
		res.FailWithMsg("请勿重复评论", c)
		return
	}

	for _, request := range cr.List {
		list = append(list, models.CommentModel{
			UserID:       claims.UserID,
			OrderGoodsID: request.OrderGoodsID,
			Content:      request.Content,
			Level:        request.Level,
			Images:       request.Images,
			OrderID:      firstOrder.ID,
			GoodsID:      orderGoodsMap[request.OrderGoodsID].GoodsID,
		})
	}

	err := global.DB.Create(&list).Error
	if err != nil {
		res.FailWithMsg("订单商品评论失败", c)
		return
	}

	// 如果这个订单下的所有商品都评论完了，那就改一下订单的状态
	var commentList []models.CommentModel
	global.DB.Find(&commentList, "order_id = ?", firstOrder.ID)
	if len(commentList) == len(firstOrder.OrderGoodsList) {
		global.DB.Model(&firstOrder).Update("status", 5)
		logrus.Infof("订单 %d 已评价完成", firstOrder.ID)
	}

	res.OkWithMsg("订单商品评论成功", c)

}
