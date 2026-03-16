package pay_service

import (
	"fmt"
	"mall/global"
)

type InlinePay struct {
}

func (InlinePay) Pay(no string, price int) (payUrl string, err error) {

	return fmt.Sprintf("%s?no=%s", global.Config.Pay.WebPayUrl, no), err
}
