package main

import "fmt"

var (
	vvodOne int
	vvodTwo int
	op      string
)

func vvod() bool {
	fmt.Println("Привет! Напиши первое число")
	if _, err := fmt.Scanln(&vvodOne); err != nil {
		fmt.Println("Ошибка: введите число")
		return false
	}

	fmt.Println("Напиши действие: + - * /")
	if _, err := fmt.Scanln(&op); err != nil {
		fmt.Println("Ошибка: введите действие + - * /")
		return false
	}

	fmt.Println("Напиши второе число")
	if _, err := fmt.Scanln(&vvodTwo); err != nil {
		fmt.Println("Ошибка: введите число")
		return false
	}

	return true
}

func match() {
	switch op {
	case "+":
		fmt.Println("Ответ:", vvodOne+vvodTwo)
	case "-":
		fmt.Println("Ответ:", vvodOne-vvodTwo)
	case "*":
		fmt.Println("Ответ:", vvodOne*vvodTwo)
	case "/":
		if vvodTwo == 0 {
			fmt.Println("Ошибка: на ноль делить нельзя")
			return
		}
		fmt.Println("Ответ:", vvodOne/vvodTwo)
	default:
		fmt.Println("Ошибка: неизвестное действие")
	}
}

func main() {
	if vvod() {
		match()
	}
}
