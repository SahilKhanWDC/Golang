package main

import "fmt"

func main() {
	var name string = "sahil khan"
	fmt.Println("Hello, " + name)
	fmt.Printf("type of the variable is %T\n", name)

	var isLoggedin bool = false
	fmt.Println(isLoggedin)
	fmt.Printf("type of the variable is %T\n", isLoggedin)

	var num int = 256
	fmt.Println(num)
	fmt.Printf("type of the variable is %T\n", num)	
}