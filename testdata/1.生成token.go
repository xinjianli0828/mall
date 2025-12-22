package main

import (
	"fmt"
	"mall/core"
	"mall/flags"
	"mall/global"
	"mall/utils/jwts"
	"time"
)

func main() {
	core.InitLogger()
	flags.Parse()
	global.Config = core.ReadConfig()
	token, err := jwts.SetToken(jwts.Claims{
		UserID: 1,
		RoleID: 1,
	})
	fmt.Println(token, err)
	claims, err := jwts.CheckToken(token)
	fmt.Println(claims, err)

	token, _ = jwts.SetToken(jwts.Claims{UserID: 1, RoleID: 1})
	fmt.Println("token:", token)

	claims, err = jwts.CheckToken(token)
	if err != nil {
		fmt.Println("err:", err)
		fmt.Println("now :", time.Now().Unix())
		fmt.Println("exp :", claims.RegisteredClaims.ExpiresAt.Unix())
	}
}
