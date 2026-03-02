package main

import (
	"fmt"
	"net/http"
)

func handler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Hello Simar")
}

func getHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodGet {
		fmt.Fprintln(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
}

func main() {
	http.HandleFunc("/", getHandler)
	http.HandleFunc("/get", getHandler)
	http.HandleFunc("/post", getHandler)
	fmt.Println("Server Running at port 8080...")
	http.ListenAndServe(":8080", nil)
}
