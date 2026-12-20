package fetch

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
)

// JSON gets url with client, stopping when ctx is done, and decodes the JSON
// body into v. A status other than 200 is an error (and v is left alone). The
// response body is always closed.
func JSON(ctx context.Context, client *http.Client, url string, v any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, url, nil)
	if err != nil {
		return err
	}
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("GET %s: %s", url, resp.Status)
	}
	return json.NewDecoder(resp.Body).Decode(v)
}
