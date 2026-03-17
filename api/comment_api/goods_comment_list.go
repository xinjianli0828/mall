package comment_api

import (
	"github.com/gin-gonic/gin"
	"mall/global"
	"mall/middleware"
	"mall/models"
	"mall/service/common"
	"mall/utils/res"
	"time"
)

type GoodsCommentListRequest struct {
	models.PageInfo
	GoodsID     uint  `form:"goodsID" binding:"required"`
	CommentType int8  `form:"commentType"` // 0 全部 1好评 2 中评 3 差评
	IsImages    *bool `form:"isImages"`
}
type GoodsCommentListResponse struct {
	Content      string    `json:"content"`
	Level        int8      `json:"level"` // 满意度 1-5
	Images       []string  `json:"images"`
	UserNickname string    `json:"userNickname"`
	UserAvatar   string    `json:"userAvatar"`
	CreatedAt    time.Time `json:"createdAt"`
}

func (CommentApi) GoodsCommentListView(c *gin.Context) {
	cr := middleware.GetBind[GoodsCommentListRequest](c)
	query := global.DB.Where("")
	if cr.IsImages != nil {
		if *cr.IsImages {
			// 查带图的
			query.Where("images <> '[]'")
		} else {
			// 查不带图的
			query.Where("images = '[]'")
		}
	}
	switch cr.CommentType {
	case 1:
		query.Where("level in ?", []int8{4, 5})
	case 2:
		query.Where("level in ?", []int8{3})
	case 3:
		query.Where("level in ?", []int8{1, 2})
	}

	_list, count, _ := common.QueryList(models.CommentModel{
		GoodsID: cr.GoodsID,
	}, common.QueryOption{
		PageInfo: cr.PageInfo,
		Where:    query,
		Preloads: []string{"UserModel"},
	})
	var list = make([]GoodsCommentListResponse, 0)
	for _, model := range _list {
		list = append(list, GoodsCommentListResponse{
			Content:      model.Content,
			Level:        model.Level,
			Images:       model.Images,
			UserNickname: model.UserModel.Nickname,
			UserAvatar:   model.UserModel.Avatar,
			CreatedAt:    model.CreatedAt,
		})
	}
	res.OkWithList(list, count, c)
}
