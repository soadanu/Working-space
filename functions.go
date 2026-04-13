package main

import "fmt"

func isEven(n int) bool {
	return n%2 == 0
}

func classify(n int) string {
	switch {
	case n < 0:
		return "negative"
	case n == 0:
		return "zero"
	case isEven(n):
		return "positive even"
	default:
		return "positive odd"
	}
}

func main() {
	numbers := []int{-5, 0, 4, 7, 12}

	for i := 0; i < len(numbers); i++ {
		fmt.Println(numbers[i], "→", classify(numbers[i]))
	}
}
