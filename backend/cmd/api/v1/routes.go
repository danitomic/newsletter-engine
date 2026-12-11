package v1

import (
	"net/http"
	"newsletter-engine/internal/subscribers"
)

func RegisterV1Routes(mux *http.ServeMux) {
	v1Mux := http.NewServeMux()

	//Subscribers
	v1Mux.HandleFunc("POST /subscribe", subscribers.HandleSubscribe)

	mux.Handle("/v1/", http.StripPrefix("/v1", v1Mux))
}
