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
	http.ListenAndServe(":8083", nil)
}
