// package main

// import "fmt"

// func isEven(n int) bool {
// 	return n%2 == 0
// }

// func add(x, y int) int {
// 	return x + y
// }

// func subtract(x, y int) int {
// 	return x - y
// }

// func multiply(x, y int) int {
// 	return x * y
// }

// func divide(x, y int) int {
// 	return x / y
// }

// func sumEvenItArray(numbers []int, criteria func(int) bool) int {
// 	total := 0
// 	for index, value := range numbers {
// 		if criteria(value) {
// 			total += value
// 			fmt.Printf("Index: %d, Value: %d\n", index, value)
// 		}
// 	}
// 	return total

// }

// func calc(x, y int, operation func(int, int) int) int {
// 	result := operation(x, y)
// 	return result
// }

// func main() {
// 	fmt.Println("Addition: ", calc(10, 5, add))
// 	fmt.Println("Subtraction: ", calc(10, 5, subtract))
// 	fmt.Println("Multiplication: ", calc(10, 5, multiply))
// 	fmt.Println("Division: ", calc(10, 5, divide))

// 	numbers := []int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
// 	totalEven := sumEvenItArray(numbers, isEven)
// 	fmt.Println("Total Even Numbers: ", totalEven)
// }
