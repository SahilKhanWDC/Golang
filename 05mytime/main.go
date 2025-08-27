package main

import (
	"fmt"
	"time"
)

func main() {
	fmt.Println("welcomr to time library of golang")
	presentTime := time.Now()
	fmt.Println("Current time is:", presentTime)
	fmt.Println(presentTime.Format("01-02-2006 Monday"))			

	createdDate := time.Date(2021,time.August,18,15,30,0,0,time.UTC)
	fmt.Println("Created date is:", createdDate)
}