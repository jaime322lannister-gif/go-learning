package main

import "fmt"

func main() {
	cafeName := "Starbucks"
	price := 12
	quantity := 2
	tip := 1

	fmt.Println("Кофейня:", cafeName)
	fmt.Printf("Цена: %d$\n", price)
	fmt.Printf("Количество: %dшт.\n", quantity)
	fmt.Printf("Чаевые: %d$\n", tip)
	fmt.Printf("Итого: %d$\n", price*quantity+tip)
	fmt.Printf("%s: %d$\n", cafeName, price)
}
