package models

// OrderModel 订单
type OrderModel struct {
	Model
	UserID          uint              `json:"userID"`                      // 用户ID
	UserModel       UserModel         `gorm:"foreignKey:UserID" json:"-"`  // 用户
	AddrID          uint              `json:"addrID"`                      // 地址ID
	OrderGoodsModel []OrderGoodsModel `gorm:"foreignKey:OrderID" json:"-"` // 订单商品
	PayType         int8              `json:"payType"`                     // 支付方式
	Price           int               `json:"price"`                       // 订单的价格
	Coupon          int               `json:"coupon"`                      // 优惠的金额
	No              string            `json:"no"`                          // 订单号
	Status          int8              `json:"status"`                      // 订单状态
}

// OrderGoodsModel 订单商品
type OrderGoodsModel struct {
	Model
	OrderID    uint       `json:"orderID"` // 订单ID
	OrderModel OrderModel `gorm:"foreignKey:OrderID" json:"-"`
	GoodsID    uint       `json:"goodsID"` // 商品ID
	GoodsModel GoodsModel `gorm:"foreignKey:OrderID" json:"-"`
	UserID     uint       `json:"userID"` // 用户ID
	UserModel  UserModel  `gorm:"foreignKey:UserID" json:"-"`
	Price      uint       `json:"price"` // 商品价格
	Num        uint       `json:"num"`   // 商品数量
}
