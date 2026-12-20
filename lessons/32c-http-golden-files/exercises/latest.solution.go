package release

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
)

// Latest asks base + "/latest" for the newest version, which the server sends as
// {"version":"1.27.5"}. A status other than 200, or a body without a version, is an error.
func Latest(ctx context.Context, client *http.Client, base string) (string, error) {
	req, err := http.NewRequestWithContext(ctx, "GET", base+"/latest", nil)
	if err != nil {
		return "", err
	}
	res, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer res.Body.Close()
	if res.StatusCode != http.StatusOK {
		return "", fmt.Errorf("latest: %s", res.Status)
	}
	var body struct {
		Version string `json:"version"`
	}
	if err := json.NewDecoder(res.Body).Decode(&body); err != nil {
		return "", fmt.Errorf("latest: %w", err)
	}
	if body.Version == "" {
		return "", errors.New("latest: no version in the response")
	}
	return body.Version, nil
}
