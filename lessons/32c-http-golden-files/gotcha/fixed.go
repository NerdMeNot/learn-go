package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

// Hello sets its headers first, then writes the body.
func Hello(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprint(w, `{"greeting":"hello"}`)
}

func main() {
	// rec.Result() gives the response as it was sent, as a client would see it.
	rec := httptest.NewRecorder()
	Hello(rec, httptest.NewRequest("GET", "/", nil))
	fmt.Println("the test sees:", rec.Result().Header.Get("Content-Type"))

	srv := httptest.NewServer(http.HandlerFunc(Hello))
	defer srv.Close()
	res, err := http.Get(srv.URL)
	if err != nil {
		panic(err)
	}
	res.Body.Close()
	fmt.Println("a client gets:", res.Header.Get("Content-Type"))
}
