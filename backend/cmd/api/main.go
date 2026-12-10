package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	fmt.Println("Newsletter Engine")

	mux := http.NewServeMux()

	mux.HandleFunc("/health", healthHandler)

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Api is ok")
}
