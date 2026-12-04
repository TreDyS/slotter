package main

import (
	"fmt"
)

func main() {
	fmt.Println("Как тебя зовут?")
	var name string
	fmt.Scan(&name)

	fmt.Println("Привет, " + name + "! Я Slotter, веду твое расписание")
	fmt.Println("Команды: add, book, cancel, move, list, free, exit")

	for {
		var cmd string
		fmt.Scan(&cmd)

		if cmd == "exit" {
			break
		}

		switch cmd {

		case "add":
			var t string
			fmt.Scan(&t)
			if minutes(t) == -1 {
				fmt.Println("Неверное время " + t)
			} else {
				fmt.Println("Слот " + t + " добавлен")
			}

		default:
			fmt.Println("Нет такой команды: " + cmd)
		}
	}
}
