package main

import (
	"fmt"
)

func main() {
	var age, name = login(15, 20, "Tom", "Soyer")
	fmt.Println(age, " ", name)
}

func login(age1, age2 int, surname1, surname2 string) (int, string) {
	return age1 + age2, surname1 + " " + surname2
}
