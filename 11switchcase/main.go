package main

import (
	"fmt"
	"math/rand"
	"time"
)

func main() {
	fmt.Println("welcome to switch cases")

	rand.Seed(time.Now().UnixNano())
	diceNumber := rand.Intn(6) + 1
	fmt.Println("The value of the dice is", diceNumber)

	switch diceNumber {
	case 1:
		fmt.Println("You rolled a one! Try again.")
	case 2:
		fmt.Println("You rolled a two! Not bad.")
	case 3:
		fmt.Println("You rolled a three! Good roll.")
	case 4:
		fmt.Println("You rolled a four! Nice one.")
	case 5:
		fmt.Println("You rolled a five! Great job.")
	case 6:
		fmt.Println("You rolled a six! Excellent!")
	default:
		fmt.Println("Invalid roll. Please try again.")
	}
}