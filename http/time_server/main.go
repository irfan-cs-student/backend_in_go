package main

import (
	"fmt"
	"log"
	"net/http"
	"time"
)

func currentTime(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, time.Now())
}
func main() {
	http.HandleFunc("/time", currentTime)
	log.Fatal(http.ListenAndServe(":8082", nil))
}
