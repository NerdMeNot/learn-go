package health

import (
	"encoding/json"
	"net/http"
)

// Health answers GET with status 200, Content-Type application/json and the body
// {"status":"ok"}. Any other method gets 405 Method Not Allowed with an Allow: GET header.
func Health(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", "GET")
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
