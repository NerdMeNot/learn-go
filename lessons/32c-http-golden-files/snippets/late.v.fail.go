package weather

import (
	"fmt"
	"net/http"
)

// Today writes the body first and sets the header second.
func Today(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `{"temp_c":19}`)
	w.Header().Set("Content-Type", "application/json")
}
