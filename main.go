package main

import "fmt"

func main() {
	shop := "7eleven"
	price := 12
	count := 2

	fmt.Printf("Магазин: %s\n", shop)
	fmt.Printf("Цена: %d$\n", price)
	fmt.Printf("Итого: %d$\n", price*count)

	printGrades()

	printPassengers()
}

func printGrades() {
	grades := []int{5, 3, 4, 5, 2, 4}
	goodCount := 0
	maxGrade := grades[0]
	minGrade := grades[0]
	sumGrades := 0

	for p, g := range grades {
		fmt.Println("Позиция:", p, "Оценка:", g)
		if g >= 4 {
			goodCount++
		}
		if g > maxGrade {
			maxGrade = g
		}
		if g < minGrade {
			minGrade = g
		}
		sumGrades += g
	}
	fmt.Println("Хороших оценок:", goodCount)
	fmt.Println("Максимальная оценка:", maxGrade)
	fmt.Println("Минимальная оценка:", minGrade)
	fmt.Println("Сумма:", sumGrades)
}
func printPassengers() {
	passengers := []int{1, 1, 2, 3, 1, 4, 1, 3, 1}
	passengersCount := 0

	for _, p := range passengers {
		passengersCount += p
	}
	fmt.Println("Число пассажиров:", passengersCount)
}
