package main

import (
	"fmt"
	"net/http"
)

func hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello!")
}
func main() {
	http.HandleFunc("/hello", hello)
	fmt.Println("Starting server on port 8083")
	http.ListenAndServe(":8083", nil)
}
