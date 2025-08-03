package main

import "fmt"

func main() {
	fmt.Println("welcome to the class on pointers")

	var ptr *int
	fmt.Println("Pointer value:", ptr)

	num := 23
	var ptr2 = &num
	fmt.Println("Pointer to num:", ptr2)
	fmt.Println("value to pointer num is:", *ptr2)
}