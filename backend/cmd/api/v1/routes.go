package v1

import (
	"fmt"
	"net/http"
)

func RegisterV1Routes(mux *http.ServeMux) {
	v1Mux := http.NewServeMux()

	v1Mux.HandleFunc("GET /subscribe", subscribe)

	mux.Handle("/v1/", http.StripPrefix("/v1", v1Mux))
}

func subscribe(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Subscribed to the newsletter")
}
