package main

import "fmt"

func main() {
	numbers := []int{3, 8, 1, 9, 4, 7, 12, 2}
	minNum := numbers[0]
	maxNum := numbers[0]
	sum := 0

	for _, n := range numbers {
		if n < minNum {
			minNum = n
		}
		if n > maxNum {
			maxNum = n
		}
		sum += n
	}

	fmt.Println("Макс. число:", maxNum)
	fmt.Println("Мин. число:", minNum)
	fmt.Println("Сумма:", sum)
}

