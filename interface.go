package main

import "fmt"

type Auto interface {
	StepOnGas()
}
type BMW struct{}

func (b BMW) StepOnGas() {
	fmt.Println("Я БМВ!! 550 лошадок! жмем на газ")
}

type Zhiga struct{}

func (z Zhiga) StepOnGas() {
	fmt.Println("Я жига! 50 лошадок! пробуем не развалиться")
}

func ride(auto Auto) {
	fmt.Println("Я водитель!")
	fmt.Println("Я сажусь в свою машину!")
	fmt.Println("Я нажимаю на газ...!")
	auto.StepOnGas()
}

func main() {
	bmw := BMW{}
	//zhiga := Zhiga{}
	ride(bmw)
}
