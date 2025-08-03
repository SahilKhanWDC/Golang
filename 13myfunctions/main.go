package main

import "fmt"

func main() {
	fmt.Println("welcome to functions in Go")

	result := adder(3, 5)
	fmt.Println("Result of adder:", result)
}

func adder(a int, b int) int {
	return a + b
}