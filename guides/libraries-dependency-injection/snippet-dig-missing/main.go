package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	"go.uber.org/dig"
)

func main() {
	c := dig.New()
	// Provide only records each constructor and what it needs and returns; nothing runs yet.
	for _, err := range []error{
		c.Provide(NewConfig),
		c.Provide(NewLogger),
		c.Provide(NewStore), // without dig.As: provides *Store, not Users
		c.Provide(NewGreeter),
		c.Provide(NewMux),
	} {
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			os.Exit(1)
		}
	}

	// Invoke builds what the function asks for, and everything that needs, in order.
	err := c.Invoke(func(mux *http.ServeMux) {
		srv := httptest.NewServer(mux)
		defer srv.Close()
		demo(srv.URL)
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
