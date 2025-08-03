package main

import (
	"fmt"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
)

func main() {
	fmt.Println("welcome to the get url handling")
	// performGetRequest()
	// performPostMethod()
	performPostFormMethod()
}

func performGetRequest() {
	const myurl = "http://localhost:8000/get"
	res,err := http.Get(myurl)
	if err != nil {
		panic(err)
	}
	defer res.Body.Close()
	fmt.Println("Response Status:", res.Status)

	content, _ := ioutil.ReadAll(res.Body)
	fmt.Println("Response Body:", string(content))

}

func performPostMethod(){
	const myurl = "http://localhost:8000/post"

	reqBody := strings.NewReader(`
		{
			"name":"sahilkhan",
			"email":"sahilkhan@gmail.com",
			"college":"manit bhopal"
		}
	`)
	res,err := http.Post(myurl,"application/json", reqBody)
	if err != nil{
		panic(err)
	}
	defer res.Body.Close()
	content, _ := ioutil.ReadAll(res.Body)
	fmt.Println("Response Status:", res.Status)
	fmt.Println("Response Body:", string(content))

}

func performPostFormMethod(){
	const myurl = "http://localhost:8000/postform"

	data := url.Values{}
	data.Add("name","sahilkhan")
	data.Add("email","sahilkhan@gmail.com")
	data.Add("college","manit bhopal")

	res, err := http.PostForm(myurl,data)
	if err != nil{
		panic(err)
	}
	defer res.Body.Close()
	content,_ := ioutil.ReadAll(res.Body)
	fmt.Println("response is :",string(content))
}