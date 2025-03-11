package main

import (
	"fmt"
	"net/http"
)

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "Hello from Go API Server!\n")
	})

	fmt.Println("Starting API server on :8080")
	http.ListenAndServe(":8080", nil)
}
