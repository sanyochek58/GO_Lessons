package main

import "fmt"

func hello() {
	fmt.Println("Hello from hello function!")
}

func add(x int, y int) int {
	return x + y
}

func sumNumbers(numbers ...int) int {
	total := 0
	for _, number := range numbers {
		total += number
	}
	return total
}

func userInfo(x, y int, firstName, lastName string) (age int, fullname string) {
	age = x + y
	fullname = firstName + " " + lastName
	return
}

func recusive(n int) int {
	if n == 0 {
		return 1
	}
	return n * recusive(n-1)
}

func main() {
	// Вызов функций
	hello()
	result := add(5, 7)
	fmt.Println("5 + 7 =", result)

	totalSum := sumNumbers(1, 2, 3, 4, 5)
	fmt.Println("Sum of numbers:", totalSum)

	age, fullname := userInfo(20, 5, "John", "Doe")
	fmt.Println("Age:", age)
	fmt.Println("Full Name:", fullname)

	fact := recusive(5)
	fmt.Println("Factorial of 5:", fact)
}
