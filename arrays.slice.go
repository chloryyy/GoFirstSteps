package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func main() {
	// u := user.NewUser("pavel", 32, "+43434343", false, 2.5)
	// fmt.Println(u)

	// pp.Println(u)

	// userArray := []user.User{
	// 	user.NewUser("danil", 32, "+3", false, 3.1),
	// 	user.NewUser("qq", 43, "+323", true, 7.3),
	// }
	// fmt.Println("len: ", len(userArray))
	// fmt.Println("cap:", cap(userArray))
	// userArray = append(
	// 	userArray,
	// 	user.NewUser("Vitalik", 32, "+333", false, 4.3))

	// for i, v := range userArray {
	// 	pp.Println("index:", i)
	// 	pp.Println(v)
	// 	userArray[i].Rating += 2
	// }

	// for i, v := range userArray {
	// 	pp.Println("index:", i)
	// 	pp.Println(v)
	// }

	// fmt.Println("len: ", len(userArray))
	// fmt.Println("cap:", cap(userArray))

	// intSlice := make([]int, 0)
	// intSlice = append(intSlice, 10)
	// intSlice = append(intSlice, 12)
	// intSlice = append(intSlice, 150)
	// fmt.Print(intSlice, len(intSlice), cap(intSlice))

	// weather := map[int]int{
	// 	11: +3,
	// 	12: 9,
	// 	13: 6,
	// 	14: -4,
	// 	15: 1,
	// }

	// pp.Println(weather)

	scanner := bufio.NewScanner(os.Stdin)

	for {
		fmt.Print("Введите команду: ")

		if ok := scanner.Scan(); !ok {
			fmt.Println("Ошибка ввода")
			return
		}

		text := scanner.Text()

		fields := strings.Fields(text)

		if len(fields) == 0 {
			fmt.Println("Вы ничего не ввели")
			return
		}

		fmt.Println("text:", text)

		fmt.Println("Команда:", fields[0])

		cmd := fields[0]

		if cmd == "выйти" {
			fmt.Println("до скорого!")
			return
		}
		if cmd == "добавить" {
			fmt.Println("Вы хотите добавить")
			fmt.Println("")
		} else if cmd == "удалить" {
			fmt.Println("Вы хотите удалить")
			fmt.Println("")
		} else if cmd == "help" {
			fmt.Println("--эта команда позволяет увидеть доступные команды")
			fmt.Println("")
		} else {
			fmt.Println("Вы ввели неизвестную команду")
			fmt.Println("")
		}
	}
}
