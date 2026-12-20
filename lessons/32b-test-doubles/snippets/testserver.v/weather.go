package weather

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
)

// Client calls a weather API. BaseURL and HTTP are fields, so a test can point them anywhere.
type Client struct {
	BaseURL string
	HTTP    *http.Client
}

// Temp returns the temperature in a city, in °C.
func (c *Client) Temp(ctx context.Context, city string) (float64, error) {
	u := c.BaseURL + "/v1/current?city=" + url.QueryEscape(city)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, u, nil)
	if err != nil {
		return 0, err
	}
	resp, err := c.HTTP.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("weather: %s", resp.Status)
	}
	var body struct {
		TempC float64 `json:"temp_c"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&body); err != nil {
		return 0, fmt.Errorf("weather: %w", err)
	}
	return body.TempC, nil
}
