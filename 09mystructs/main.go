package main

import "fmt"

func main() {
	fmt.Println("welcome to my structs")

	sahil := User{
		Name :   "Sahil",
		Email:  "sahilkhan@gmail.com",
		Degree: "B.Tech",
		College: "NIT Bhopal",
		Rollno: 12345,
	}

	fmt.Println(sahil)
	fmt.Printf("user details are: %+v\n", sahil)

}

type User struct {
	Name    string
	Email   string
	Degree  string
	College string
	Rollno  int
}
