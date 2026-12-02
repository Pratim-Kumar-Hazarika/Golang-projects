package main

import "fmt"

func main() {
	fmt.Println("Welcome to functions")
	result := proAddr(5, 6, 7, 8, 9)
	fmt.Println(result)
}

func addr(value1, value2 int) int {
	return value1 + value2
}

func proAddr(values ...int) int {
	total := 0

	for _, x := range values {
		total = total + x
	}
	return total
}
