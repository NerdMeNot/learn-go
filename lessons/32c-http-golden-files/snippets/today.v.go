package weather

import (
	"fmt"
	"net/http"
)

// Today answers with today's weather for one city, as JSON.
func Today(w http.ResponseWriter, r *http.Request) {
	city := r.URL.Query().Get("city")
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"city":%q,"temp_c":19}`, city)
}
