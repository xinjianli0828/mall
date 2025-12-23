package ctype

type CouponType int8

const (
	CouponGeneralType   CouponType = 1 // 通用券
	CouponConditionType CouponType = 2 // 满减券
	CouponCategoryType  CouponType = 3 // 门类券
	CouponGoodsType     CouponType = 4 // 商品券
)
