package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// Hello writes its JSON body, then sets the Content-Type header.
func Hello(w http.ResponseWriter, r *http.Request) {
	fmt.Fprint(w, `{"greeting":"hello"}`)
	w.Header().Set("Content-Type", "application/json")
}

func main() {
	// What a test with a recorder reads.
	rec := httptest.NewRecorder()
	Hello(rec, httptest.NewRequest("GET", "/", nil))
	fmt.Println("the test sees:", rec.Header().Get("Content-Type"))

	// What a real client receives.
	srv := httptest.NewServer(http.HandlerFunc(Hello))
	defer srv.Close()
	res, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	res.Body.Close()
	fmt.Println("a client gets:", res.Header.Get("Content-Type"))
}
