package main

import (
	"net/http/httptest"
	"os"
)

// main is the composition root: the one place that knows every concrete type and builds
// them in order. Each line passes what the next constructor needs.
func main() {
	cfg := NewConfig()
	log := NewLogger()
	store, err := NewStore(log)
	if err != nil {
		log.Error("store", "err", err)
		os.Exit(1)
	}
	greeter := NewGreeter(cfg) // the store is forgotten
	mux := NewMux(greeter, log)

	srv := httptest.NewServer(mux)
	defer srv.Close()
	demo(srv.URL)
}
