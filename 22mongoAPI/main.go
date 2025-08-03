package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/SahilKhanWDC/mongoAPI/router"
)

func main() {

	r:= router.Router()
	fmt.Println("server is getting started...")
	log.Fatal(http.ListenAndServe(":4000", r))
	fmt.Println("server is running on port 4000...")
}