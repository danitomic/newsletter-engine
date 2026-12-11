package main

import (
	"fmt"
	"log"
	"net/http"
	v1 "newsletter-engine/cmd/api/v1"
)

func main() {
	fmt.Println("Newsletter Engine")

	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", healthHandler)

	v1.RegisterV1Routes(mux)

	err := http.ListenAndServe(":8080", mux)

	if err != nil {
		log.Fatal(err)
	}

	fmt.Println("Server running at http://localhost:8080")
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Api is ok")
}
