package main

import (
	"fmt"
	"log"
	"net/http"
)

// Query parameters: /greet?name=Irfan
func greet(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "GET only", http.StatusMethodNotAllowed)
		return
	}
	name := r.URL.Query().Get("name")
	if name == "" {
		name = "friend"
	}
	fmt.Fprintf(w, "Hello, %s!\n", name)
}

func main() {
	http.HandleFunc("/greet", greet)
	log.Println("Server running at http://localhost:8080/greet")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", nil))
}
