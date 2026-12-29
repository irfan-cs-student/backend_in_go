package main

import (
	"fmt"
	"net/http"
)

func homeHandler(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	fmt.Fprint(w, "This is ur defualt catch_up url section . ")
}
func studentsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.WriteHeader(http.StatusMethodNotAllowed)
		fmt.Fprint(w, "not allowed")
	}
	fmt.Println("_________student Handler Executed_____")
	fmt.Println("method: ", r.Method)
	fmt.Println("URL: ", r.URL)
	fmt.Println("URL.Path: ", r.URL.Path)
	fmt.Println("Host:", r.Host)

	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "irfan bahi !!!!!!!")

}
func aboutHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, "Irfan is Computer Science Student. Currently in 5th.")

}
func contactHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, " Contact me through my bio details. ")

}

func main() {
	http.HandleFunc("/", homeHandler)
	http.HandleFunc("/students", studentsHandler)
	http.HandleFunc("/about", aboutHandler)
	http.HandleFunc("/contact", contactHandler)

	http.ListenAndServe(":8080", nil)

}
