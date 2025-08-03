package main

import "fmt"

func main() {
	fmt.Println("welcome to defers")

	for i:=0;i<5;i++ {
		defer fmt.Println(i)
	}
}