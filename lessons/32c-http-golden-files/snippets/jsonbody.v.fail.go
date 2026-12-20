package weather

import (
	"encoding/json"
	"net/http"
)

type Forecast struct {
	City  string `json:"city"`
	TempC int    `json:"temp_c"`
}

func Today(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(Forecast{City: "Lima", TempC: 19})
}
