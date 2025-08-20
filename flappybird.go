package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	//🐤
	//🔩
	score := 0
	for {
		fmt.Println("------------------------")
		fmt.Println("подлетаю к трубе!")
		fmt.Println("🐤🔩🔩")
		fmt.Println("")

		fmt.Println("пролетаю трубу!")
		fmt.Println("🔩🐤🔩")
		fmt.Println("")

		if rand.Intn(4) == 1 {
			fmt.Println("я врезался в трубу!!!")
			fmt.Println("🔩XXXXXXX🔩")
			break
		}
		fmt.Println("пролетел трубу!")
		fmt.Println("🔩🔩🐤")
		fmt.Println("")

		score++
		fmt.Println("Счет:", score)
		fmt.Println("------------------------")
		fmt.Println("")
		time.Sleep(500 * time.Millisecond)
	}
}
