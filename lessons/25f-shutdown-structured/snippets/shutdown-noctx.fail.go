package main

import "net/http"

func main() {
	srv := &http.Server{Addr: "127.0.0.1:0"}
	go srv.ListenAndServe()
	srv.Shutdown() // can you leave the context out?
}
