// A retry loop that sends the same *http.Request again. With a *strings.Reader
// body, NewRequest sets GetBody and the Transport rewinds the body itself. With
// any other io.Reader, the first attempt read the body to its end.
package main

import (
	"fmt"
	"io"
	"net/http"
	"strings"
)

func main() {
	up := newUpstream()
	defer up.Close()

	bodies := []struct {
		name string
		body io.Reader
	}{
		{"strings.NewReader", strings.NewReader("hello")},
		{"a wrapped reader", io.MultiReader(strings.NewReader("hello"))},
	}
	for i, b := range bodies {
		req, _ := http.NewRequest("POST", fmt.Sprintf("%s/echo?fail=1&k=%d", up.URL, i), b.body)
		fmt.Printf("%s: GetBody set %v, ContentLength %d\n", b.name, req.GetBody != nil, req.ContentLength)
		for range 2 {
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				fmt.Println("  error:", up.hide(err.Error()))
				continue
			}
			body, _ := io.ReadAll(resp.Body)
			resp.Body.Close()
			fmt.Printf("  %s %q\n", resp.Status, strings.TrimSpace(string(body)))
		}
	}
}
