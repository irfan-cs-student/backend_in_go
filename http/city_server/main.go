package main

import "net/http"

func cityHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("City: Lahore"))
}

func main() {
	http.HandleFunc("/city", cityHandler)
	http.ListenAndServe(":8088", nil)
}