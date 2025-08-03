package main

import (
	"fmt"
	"log"
	"net/http"
	"sync"
)

var signals = []string{"test"}

var mut sync.Mutex
var wg sync.WaitGroup

func main() {
	// greeter("sahil")
	// go greeter("khan")
	websites := []string{
		"https://www.google.com",
		"https://www.bing.com",
		"https://www.duckduckgo.com",
		"https://github.com",
		"https://www.stackoverflow.com",
	}

	for _, website := range websites {
		go getcode(website)
		wg.Add(1)
	}
	wg.Wait()
	fmt.Println(signals)
}

// func greeter(s string) {
// 	for i := 0; i < 4; i++ {
// 		fmt.Println(s)
// 	}
// }

func getcode(endpoint string){
	defer wg.Done()
	res, err := http.Get(endpoint)
	if err != nil {
		log.Fatal(err)
	} else {

		mut.Lock()
		signals = append(signals, endpoint)
		mut.Unlock()

		fmt.Printf("%d status code for %s\n",res.StatusCode,endpoint)
	}
	
}