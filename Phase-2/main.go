package main

import (
	"fmt"
	"net/http"
)

func Helloworld(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello World")
}

func main() {
	http.HandleFunc("/hello", Helloworld)
	fmt.Println("Welcome to the server, it's running on port 9876")
	http.ListenAndServe(":9876", nil)
}