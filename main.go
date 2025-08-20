package main

import (
	"newstudy/payments"
	"newstudy/payments/methods"

	"github.com/k0kubun/pp"
)

func main() {
	method := methods.NewBonus()
	paymentModule := payments.NewPaymentModule(method)

	paymentModule.Pay("Бургер", 5)
	idGame := paymentModule.Pay("Игра", 20)
	idPhone := paymentModule.Pay("Телефон", 500)

	paymentModule.Cancel(idPhone)

	allInfo := paymentModule.AllInfo()
	pp.Println(allInfo)

	gameinfo := paymentModule.Info(idGame)

	pp.Println("game info:", gameinfo)
}
