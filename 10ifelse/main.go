package main

import "fmt"

func main() {
	fmt.Println("welcome to if else in golang")
	marks := 75

	if marks > 80 {
		fmt.Println("you are pass")
	} else if marks > 60 {
		fmt.Println("you are average")
	} else {
		fmt.Println("you are fail")
	}
}