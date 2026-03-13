package user_center_api

import (
	"mall/api/user_center_api/addr_api"
	"mall/api/user_center_api/collect_api"
	"mall/api/user_center_api/look_api"
)

type UserCenterApi struct {
	LookApi    look_api.LookApi
	CollectApi collect_api.CollectApi
	AddrApi    addr_api.AddrApi
}
