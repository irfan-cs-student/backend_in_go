package main

import (
	"fmt"
	"net/http"
)

func courseHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Course: Computer Science")
}
func main() {
	http.HandleFunc("/course", courseHandler)
	http.ListenAndServe(":8084", nil)
}
