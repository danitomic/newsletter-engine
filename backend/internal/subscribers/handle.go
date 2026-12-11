package subscribers

import (
	"fmt"
	"net/http"
)

func HandleSubscribe(w http.ResponseWriter, r *http.Request) {
	fmt.Fprintln(w, "Subscribed to the newsletter")
}
