package main

import (
	"fmt"
	"time"
)

func countDown(t string) {
	for i := 0; i < 10; i++ {
		time.Sleep(time.Millisecond * 2000)
		fmt.Println(t)
	}
}

func main() {
	go countDown("Countdown")
	fmt.Println("Main started working")

	for i := 0; i < 15; i++ {
		fmt.Println("Main working...")
		time.Sleep(time.Millisecond * 1000)
	}

	fmt.Println("Main ends")
}
