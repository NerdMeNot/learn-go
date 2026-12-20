package weather

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

type Forecast struct {
	City  string `json:"city"`
	TempC int    `json:"temp_c"`
}

// Get asks the weather service at base about a city.
func Get(client *http.Client, base, city string) (Forecast, error) {
	var f Forecast
	res, err := client.Get(base + "/today?city=" + url.QueryEscape(city))
	if err != nil {
		return f, err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return f, fmt.Errorf("weather for %q: %s", city, res.Status)
	}
	err = json.NewDecoder(res.Body).Decode(&f)
	return f, err
}
