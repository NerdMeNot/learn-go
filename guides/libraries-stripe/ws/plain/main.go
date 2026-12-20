package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
)

// The same job as app/, written with the standard library only: one POST
// with a form body, one JSON answer.
func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprint(w, `{"id":"cus_1","object":"customer"}`)
	}))
	defer srv.Close()

	form := url.Values{"email": {"jenny@example.com"}}
	req, _ := http.NewRequest("POST", srv.URL+"/v1/customers", strings.NewReader(form.Encode()))
	req.Header.Set("Authorization", "Bearer sk_test_123")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		fmt.Println(err)
		return
	}
	defer resp.Body.Close()
	var c struct{ ID string }
	json.NewDecoder(resp.Body).Decode(&c)
	fmt.Println(c.ID)
}
