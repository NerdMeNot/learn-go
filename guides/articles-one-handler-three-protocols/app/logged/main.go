// The same service on :8081, behind the request logger everybody has written at least once.
package main

import (
	"fmt"
	"log"
	"net/http"

	"connectrpc.com/connect/v2"
	"connectrpc.com/connect/v2/connecthttp"

	"example.com/users/gen/userv1connect"
	"example.com/users/users"
)

// recorder remembers which status code the handler sent.
type recorder struct {
	http.ResponseWriter
	status int
}

func (r *recorder) WriteHeader(status int) {
	r.status = status
	r.ResponseWriter.WriteHeader(status)
}

func (r *recorder) Unwrap() http.ResponseWriter { return r.ResponseWriter }

func (r *recorder) Flush() { http.NewResponseController(r.ResponseWriter).Flush() }

func logging(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		rec := &recorder{ResponseWriter: w, status: 200}
		next.ServeHTTP(rec, r)

		verdict := "ok"
		if rec.status >= 400 {
			verdict = "ERROR"
		}
		fmt.Printf("%s  %d  %s\n", r.URL.Path, rec.status, verdict)
	})
}

func main() {
	rpc := connect.NewServer()
	userv1connect.RegisterUserServiceHandler(rpc, users.Service{})

	mux := http.NewServeMux()
	connecthttp.Mount(mux, rpc)

	server := &http.Server{Addr: ":8081", Handler: logging(mux), Protocols: new(http.Protocols)}
	server.Protocols.SetHTTP1(true)
	server.Protocols.SetUnencryptedHTTP2(true)

	fmt.Println("listening on :8081")
	log.Fatal(server.ListenAndServe())
}
