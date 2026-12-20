// demo is a stand-in for three services: one fine, one limping, one down.
package main

import (
	"fmt"
	"log"
	"net/http"
)

func main() {
	reply := func(code int, status string) http.HandlerFunc {
		return func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(code)
			fmt.Fprintf(w, `{"status": %q}`, status)
		}
	}
	mux := http.NewServeMux()
	mux.HandleFunc("/ok", reply(http.StatusOK, "ok"))
	mux.HandleFunc("/degraded", reply(http.StatusOK, "degraded"))
	mux.HandleFunc("/down", reply(http.StatusServiceUnavailable, "down"))

	fmt.Println("demo services listening on 127.0.0.1:8080")
	log.Fatal(http.ListenAndServe("127.0.0.1:8080", mux))
}
