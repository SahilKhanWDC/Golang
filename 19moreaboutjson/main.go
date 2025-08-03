package main

import (
	"encoding/json"
	"fmt"
)

type course struct {
	Name     string `json:"coursename"`
	Price    int
	Platform string `json:"website"`
	Password string `json:"-"`
	Tags    []string `json:"tags,omitempty"`
}

func main() {
	fmt.Println("welcome to the learning about json data")
	// encodeJson()
	decodeJson()
}

func encodeJson() {
	mycourses := []course{
		{"ReactJS Bootcamp", 299, "Udemy", "reactjs123", []string{"web dev", "js"}},
		{"MERN Stack", 399, "Udemy", "mern123", []string{"web dev", "js", "full stack"}},
		{"Python for Data Science", 199, "Coursera", "python123", []string{"data science", "python"}},
		{"Machine Learning A-Z", 249, "Udemy", "mlaz123", []string{"machine learning", "ai"}},
		{"Java Programming Masterclass", 299, "Udemy", "java123", nil},
	}

	myJson, err := json.MarshalIndent(mycourses, "", "\t")
	if err != nil {
		panic(err)
	}
	fmt.Printf("%s\n",myJson)
}

func decodeJson(){
	jsondatafromweb := []byte(`
		{
			"coursename": "ReactJS Bootcamp",
			"Price": 299,
			"website": "Udemy",
			"tags": ["web dev","js"]
        }
	`)

	var mycourses course
	
	checkValid := json.Valid(jsondatafromweb)

	if checkValid {
		fmt.Println("json was valid")
		json.Unmarshal(jsondatafromweb, &mycourses)
		fmt.Printf("%#v\n", mycourses)
	} else {
		fmt.Println("JSON WAS NOT VALID")
	}

	// fot the key value pair
	var myonlinedata map[string]interface{}
	json.Unmarshal(jsondatafromweb, &myonlinedata)
	fmt.Printf("%#v\n", myonlinedata)
	for k,v := range myonlinedata {
		fmt.Printf("key is %v and value is %v\n", k,v)
	}

}
