package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
)

func main() {
	// A server that answers 404 to everything.
	srv := httptest.NewServer(http.NotFoundHandler())
	defer srv.Close()

	resp, err := http.Get(srv.URL + "/tasks")
	fmt.Println("err:", err)
	if err == nil {
		fmt.Println("status:", resp.Status)
		resp.Body.Close()
	}
}
