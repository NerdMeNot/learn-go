// Register the same method and path twice, in chi and then in net/http.
package main

import (
	"fmt"
	"net/http"
	"net/http/httptest"

	"github.com/go-chi/chi/v5"
)

func say(s string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, s) }
}

func main() {
	r := chi.NewRouter()
	r.Get("/users", say("list the users"))
	r.Get("/users", say("delete the users")) // a bad merge, say

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest("GET", "/users", nil))
	fmt.Printf("chi: no complaint. GET /users answered %q\n", rec.Body.String())

	defer func() { fmt.Println("net/http:", recover()) }()
	mux := http.NewServeMux()
	mux.Handle("GET /users", say("list the users"))
	mux.Handle("GET /users", say("delete the users"))
}
