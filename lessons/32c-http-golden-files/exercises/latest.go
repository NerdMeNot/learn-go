package release

import (
	"context"
	"net/http"
)

// Latest asks base + "/latest" for the newest version, which the server sends as
// {"version":"1.27.5"}. A status other than 200, or a body without a version, is an error.
func Latest(ctx context.Context, client *http.Client, base string) (string, error) {
	panic("TODO: http.NewRequestWithContext, client.Do, check the status, decode the JSON")
}
