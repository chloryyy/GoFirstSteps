package main

import (
	"study/user"

	"github.com/k0kubun/pp"
)

func main() {
	u := user.NewUser("Петя", 32, "+33333", true, 2.2)
	pp.Println(u)
}
