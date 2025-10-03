package main

import "fmt"

func main() {
	var num int
	fmt.Println("Введите число ")
	fmt.Scanln(&num)
	fmt.Println("Вы ввели число: ", num)
}
