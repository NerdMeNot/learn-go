package fetch

import (
	"context"
	"net/http"
)

// JSON gets url with client, stopping when ctx is done, and decodes the JSON
// body into v. A status other than 200 is an error (and v is left alone). The
// response body is always closed.
func JSON(ctx context.Context, client *http.Client, url string, v any) error {
	panic("TODO: http.NewRequestWithContext, client.Do, defer resp.Body.Close(), check resp.StatusCode, json.NewDecoder(resp.Body).Decode(v)")
}
