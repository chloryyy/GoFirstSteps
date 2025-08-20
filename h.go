package main

import (
	"fmt"
)



func (u User) Greeting() {
	fmt.Println("Hello everyone!")
	fmt.Println("My name is", u.Name)
	fmt.Println("My rate is", u.Rating)
}

f

func main() {
	user := NewUser("", 32, "+375224242", true, 4.3)
	fmt.Println(user)

}
