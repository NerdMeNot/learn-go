// The books API on chi. The handlers are net/http handlers.
package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"example.com/six/books"
	"example.com/six/mw"
)

func getBook(w http.ResponseWriter, r *http.Request) {
	title := chi.URLParam(r, "title")
	b, ok := books.Find(title)
	if !ok {
		http.Error(w, "no book called '"+title+"'", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(books.Book{Title: b.Title, Author: b.Author})
}

func addBook(w http.ResponseWriter, r *http.Request) {
	var in books.Book
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"saved": in.Title})
}

func main() {
	r := chi.NewRouter()
	if os.Getenv("LOG") != "" {
		r.Use(mw.Log)
	}
	if os.Getenv("RECOVER") != "" {
		r.Use(middleware.Recoverer)
	}

	r.Get("/books/{title}", getBook)
	r.Post("/books", addBook)

	log.Fatal(http.ListenAndServe(":8002", r))
}
