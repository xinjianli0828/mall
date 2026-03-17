package models

import (
	"fmt"
	"gorm.io/gorm"
	"mall/models/ctype"
)

// UserModel 用户
type UserModel struct {
	Model
	Username string     `gorm:"size:16" json:"username"`
	Nickname string     `gorm:"size:32" json:"nickname"`
	Password string     `gorm:"size:64" json:"-"`
	Avatar   string     `gorm:"size:128" json:"avatar"`
	Email    string     `gorm:"size:64" json:"email"`
	RoleID   ctype.Role `json:"roleID"`              // 1 管理员 2 普通用户
	Ip       string     `gorm:"size:32" json:"ip"`   //登录ip
	Addr     string     `gorm:"size:64" json:"addr"` //登录地址
}

func (u UserModel) BeforeDelete(tx *gorm.DB) error {
	//删除这个人关联的信息
	fmt.Printf("删除用户%v之前\n", u.Username)
	//地址表
	var addrList []AddrModel
	tx.Find(&addrList, "user_id = ?", u.ID).Delete(&addrList)
	//收藏表
	var collectList []CollectModel
	tx.Find(&collectList, "user_id = ?", u.ID).Delete(&collectList)
	//购物车
	var carList []CarModel
	tx.Find(&carList, "user_id = ?", u.ID).Delete(&carList)
	//评论表
	var commentList []CommentModel
	tx.Find(&commentList, "user_id = ?", u.ID).Delete(&commentList)
	//订单表 订单商品 订单优惠券
	var orderList []OrderModel
	tx.Unscoped().Find(&orderList, "user_id = ?", u.ID).Delete(&orderList)
	var orderGoodsList []OrderGoodsModel
	tx.Find(&orderGoodsList, "user_id = ?", u.ID).Delete(&orderGoodsList)
	var orderCouponList []OrderCouponModel
	tx.Find(&orderCouponList, "user_id = ?", u.ID).Delete(&orderCouponList)
	//用户优惠券
	var userCouponList []UserCouponModel
	tx.Find(&userCouponList, "user_id = ?", u.ID).Delete(&userCouponList)
	//商品浏览
	var lookGoodsList []LookGoodsModel
	tx.Find(&lookGoodsList, "user_id = ?", u.ID).Delete(&lookGoodsList)
	//系统消息
	var messageList []MessageModel
	tx.Unscoped().Find(&messageList, "user_id = ?", u.ID).Delete(&messageList)
	return nil
}
