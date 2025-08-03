package main

import (
	"fmt"
	"io"
	"io/ioutil"
	"os"
)

func main() {
	fmt.Println("welcome to files in go")

	content := "this has to go in a file"
	file, err := os.Create("./myfile.txt")
	if err!=nil {
		panic(err)
	} 
	length, err := io.WriteString(file, content)
	if err!=nil {
		panic(err)
	} 
	fmt.Println("length is ", length)
	defer file.Close()
	readFile("./myfile.txt")
}

func readFile (filename string){
	data, err := ioutil.ReadFile(filename)
	if err != nil {
		panic(err)
	}
	fmt.Println("data in file is ", string(data))
}