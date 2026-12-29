package main

import (
	"fmt"
	"log"
	"net/http"
)

func student(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	fmt.Fprintln(w, "Irfan is a Computer Science student.")
}

func main() {
	http.HandleFunc("/student", student)
	log.Println("Server running at http://localhost:8081/student")
	log.Fatal(http.ListenAndServe("127.0.0.1:8081", nil))
}
