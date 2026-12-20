package health

import "net/http"

// Health answers GET with status 200, Content-Type application/json and the body
// {"status":"ok"}. Any other method gets 405 Method Not Allowed with an Allow: GET header.
func Health(w http.ResponseWriter, r *http.Request) {
	panic("TODO: check r.Method, set headers before writing, then write the body")
}
