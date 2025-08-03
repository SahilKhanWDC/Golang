package main

import "fmt"

func main() {
	fmt.Println("welcome to my maps application")

	languages := make(map[string]string)
	languages["js"] = "javascript"
	languages["py"] = "python"
	languages["rb"] = "ruby"
	languages["go"] = "golang"

	fmt.Println("Languages map:", languages)
}