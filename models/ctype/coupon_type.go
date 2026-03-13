package ctype

type CouponType int8

const (
	CouponFestivalType CouponType = 1 // 节日券
	CouponNewUserType  CouponType = 2 // 新用户券
	CouponNewGoodsType CouponType = 3 // 新商品券
	CouponGoodsType    CouponType = 4 // 商品券
	CouponGeneralType  CouponType = 5 // 一般券
)
