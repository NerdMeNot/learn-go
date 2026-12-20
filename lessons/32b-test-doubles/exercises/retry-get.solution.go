package fetch

import (
	"fmt"
	"io"
	"net/http"
)

// GetWithRetry GETs url with c, trying up to attempts times. It retries when the request
// fails or the status is 5xx, and stops at once on any other status. It returns the body
// of a 200 response, and an error for anything else. Every response body is closed.
func GetWithRetry(c *http.Client, url string, attempts int) ([]byte, error) {
	var last error
	for range attempts {
		resp, err := c.Get(url)
		if err != nil {
			last = err
			continue
		}
		if resp.StatusCode == http.StatusOK {
			body, err := io.ReadAll(resp.Body)
			resp.Body.Close()
			return body, err
		}
		resp.Body.Close()
		last = fmt.Errorf("GET %s: %s", url, resp.Status)
		if resp.StatusCode < 500 {
			return nil, last
		}
	}
	return nil, fmt.Errorf("after %d attempts: %w", attempts, last)
}
