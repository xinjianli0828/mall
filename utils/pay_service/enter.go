package pay_service

import "errors"

type PayInterface interface {
	Pay(no string, price int) (payUrl string, err error)
}

func Pay(payType int8, no string, price int) (payUrl string, err error) {
	var model PayInterface
	switch payType {
	case 1:
		model = InlinePay{}
	case 2:
		model = WxPay{}
	default:
		return "", errors.New("支付方式错误")
	}
	return model.Pay(no, price)
}
