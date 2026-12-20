package main

import (
	"fmt"
	"net/http/httptest"
	"os"
)

func main() {
	mux, err := initMux() // written by Wire in wire_gen.go
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	srv := httptest.NewServer(mux)
	defer srv.Close()
	demo(srv.URL)
}
