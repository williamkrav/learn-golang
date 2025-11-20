package main

import (
	"fmt"
	"strings"
)

func exampleFunctions() {
	fmt.Println("📚 FUNCTIONS IN GO")
	fmt.Println(strings.Repeat("-", 60))

	fmt.Println("\n1. Simple Function")
	greet("Alice")

	fmt.Println("\n2. Function with Return Value")
	result := add(5, 3)
	fmt.Printf("5 + 3 = %d\n", result)

	fmt.Println("\n3. Multiple Return Values")
	quotient, remainder := divide(10, 3)
	fmt.Printf("10 / 3 = %d remainder %d\n", quotient, remainder)

	fmt.Println("\n4. Named Return Values")
	sumTotal, product := calculate(4, 5)
	fmt.Printf("Sum: %d, Product: %d\n", sumTotal, product)

	fmt.Println("\n5. Variadic Functions")
	total := sum(1, 2, 3, 4, 5)
	fmt.Printf("Sum of 1,2,3,4,5 = %d\n", total)

	fmt.Println("\n6. Anonymous Functions (Closures)")
	multiply := func(a, b int) int {
		return a * b
	}
	fmt.Printf("Anonymous function: 6 * 7 = %d\n", multiply(6, 7))

	fmt.Println("\n7. Higher-Order Functions")
	numbers := []int{1, 2, 3, 4, 5}
	doubled := mapInts(numbers, func(n int) int { return n * 2 })
	fmt.Printf("Doubled: %v\n", doubled)

	fmt.Println("\n8. Closure with State")
	counter := makeCounter()
	fmt.Printf("Counter: %d\n", counter())
	fmt.Printf("Counter: %d\n", counter())
	fmt.Printf("Counter: %d\n", counter())
}

func greet(name string) {
	fmt.Printf("Hello, %s!\n", name)
}

func add(a, b int) int {
	return a + b
}

func divide(a, b int) (int, int) {
	return a / b, a % b
}

func calculate(a, b int) (sum int, product int) {
	sum = a + b
	product = a * b
	return
}

func sum(numbers ...int) int {
	total := 0
	for _, num := range numbers {
		total += num
	}
	return total
}

func mapInts(numbers []int, fn func(int) int) []int {
	result := make([]int, len(numbers))
	for i, n := range numbers {
		result[i] = fn(n)
	}
	return result
}

func makeCounter() func() int {
	count := 0
	return func() int {
		count++
		return count
	}
}
