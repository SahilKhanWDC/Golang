package main

import (
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/mux"
)

func main() {
	fmt.Println("welcome to the modules in golang")
	r := mux.NewRouter()
    r.HandleFunc("/", serveHome)

	log.Fatal(http.ListenAndServe(":4000",r))

}

func greeter(){
	fmt.Println("hey there mod users")
}

func serveHome(w http.ResponseWriter, r *http.Request) {	
	w.Write([]byte("<h1>welcome to the gorilla mux<h1/>"))
}