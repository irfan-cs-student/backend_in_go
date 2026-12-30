package main

import "net/http"

func statusHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Server is running"))
}

func main() {
	http.HandleFunc("/status", statusHandler)
	http.ListenAndServe(":8086", nil)
}
