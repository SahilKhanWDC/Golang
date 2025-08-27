package main

import (
	"fmt"
	"net/url"
)

const myurl string = "https://google.com/maps?q=golang&hl=en"

func main() {
	fmt.Println("welcome to the urls in Go")
	fmt.Println(myurl)

	result , _ := url.Parse(myurl) 	
	fmt.Println(result.Scheme)
	fmt.Println(result.Host)
	fmt.Println(result.Path)
	fmt.Println(result.RawQuery)
	fmt.Println(result.Port())

	qparams := result.Query()
	fmt.Printf("type of the params is :%T\n", qparams)

	partsOfUrl := &url.URL{
		Scheme:   "https",
		Host:     "google.com",
		Path:     "/maps",
		RawQuery: "q=golang&hl=en",
	}
	anotherUrl := partsOfUrl.String()
	fmt.Println(anotherUrl)
}