package fetch

import "net/http"

// GetWithRetry GETs url with c, trying up to attempts times. It retries when the request
// fails or the status is 5xx, and stops at once on any other status. It returns the body
// of a 200 response, and an error for anything else. Every response body is closed.
func GetWithRetry(c *http.Client, url string, attempts int) ([]byte, error) {
	panic("TODO: loop c.Get(url); io.ReadAll the body of a 200; close every body")
}
