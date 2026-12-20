// chi builds its middleware chain when the first route is added, so a Use after a
// route is a mistake it refuses at start-up.
package main

import (
	"fmt"
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func main() {
	r := chi.NewRouter()
	r.Get("/books/{id}", func(w http.ResponseWriter, r *http.Request) {})
	fmt.Println("route added")
	r.Use(middleware.Recoverer)
	fmt.Println("middleware added")
}
