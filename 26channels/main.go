package main

import (
	"fmt"
	"sync"
)

func main() {
	fmt.Println("channels in golang")

	myCh := make(chan int, 1)
	// myCh <- 5
	// fmt.Println(<-myCh)
	wg := &sync.WaitGroup{}

	wg.Add(2)
	//recieve only
	go func(ch <-chan int, wg *sync.WaitGroup) {
		val, isChannelOpen := <-myCh
		fmt.Println(isChannelOpen)
		fmt.Println(val)
		wg.Done()
	}(myCh, wg)

	//send only
	go func(ch chan<- int, wg *sync.WaitGroup) {
		myCh <- 5
		myCh <- 6
		close(myCh)
		wg.Done()
	}(myCh, wg)

	wg.Wait()

}