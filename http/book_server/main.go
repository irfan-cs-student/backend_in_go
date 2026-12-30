package main

import (
	"fmt"
	"net/http"
)

func bookHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Book: Go Basics")
	fmt.Fprintln(w, "Author: Example")
}

func main() {
	http.HandleFunc("/book", bookHandler)
	http.ListenAndServe(":8085", nil)
}
