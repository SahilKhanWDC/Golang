package main

import "fmt"

func main() {
	fmt.Println("welcome to the world of slices")

	slice1 := []string{"apple", "banana", "cherry"}
	fmt.Println("slice1:", slice1)
	fmt.Println("length of slice1:", len(slice1))
	fmt.Printf("type of slice1: %T\n", slice1)

	slice1 = append(slice1, "date","elderberry")
	fmt.Println("updated slice1:", slice1)

}
