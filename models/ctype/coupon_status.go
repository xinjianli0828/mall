package ctype

type CouponStatus = int8

const (
	CouponStatusNotUsed CouponStatus = 2 //未使用
	CouponStatusUsed    CouponStatus = 3 //已经使用
	CouponStatusExpire  CouponStatus = 4 //过期
	CouponStatusLock    CouponStatus = 5 //锁住
)
