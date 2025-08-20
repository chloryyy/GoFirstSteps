package main

import "fmt"

type machinegun struct{}
type minigun struct{}

type gun interface {
	shoot()
}

func (M machinegun) shoot() {
	fmt.Println("Пиу-пиу")
}

func (M minigun) shoot() {
	fmt.Println("Пиупиупиупиупиупиупиу")
}

func makefire(Gun gun) {
	Gun.shoot()
}

func main() {
	firstgun := machinegun{}
	secondgun := minigun{}

	firstgun.shoot()
	secondgun.shoot()

	makefire(firstgun)
	makefire(secondgun)

}
