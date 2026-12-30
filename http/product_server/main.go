package main

import "net/http"

func productHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Product: Laptop"))
}

func main() {
	http.HandleFunc("/product", productHandler)
	http.ListenAndServe(":8087", nil)
}