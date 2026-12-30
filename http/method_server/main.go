package main

import "net/http"

func methodHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte(r.Method))
}

func main() {
	http.HandleFunc("/method", methodHandler)
	http.ListenAndServe(":8089", nil)
}