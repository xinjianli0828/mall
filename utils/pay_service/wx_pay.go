package pay_service

import (
	"fmt"
	"mall/global"
)

type WxPay struct {
}

func (WxPay) Pay(no string, price int) (payUrl string, err error) {
	return fmt.Sprintf("%s?no=%s", global.Config.Pay.WebPayUrl, no), err
}
