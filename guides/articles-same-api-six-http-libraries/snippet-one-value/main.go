// The books API on the standard library, nothing else.
package main

import (
	"encoding/json"
	"io"
	"log"
	"net/http"
	"os"

	"example.com/six/books"
	"example.com/six/mw"
)

func getBook(w http.ResponseWriter, r *http.Request) {
	title := r.PathValue("title")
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
	dec := json.NewDecoder(r.Body)
	if err := dec.Decode(&in); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	if _, err := dec.Token(); err != io.EOF {
		http.Error(w, "one book at a time, please", http.StatusBadRequest)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(map[string]string{"saved": in.Title})
}

func main() {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /books/{title}", getBook)
	mux.HandleFunc("POST /books", addBook)

	var h http.Handler = mux
	if os.Getenv("RECOVER") != "" {
		h = mw.Recover(h) // there's no built-in one, so this is ours
	}
	if os.Getenv("LOG") != "" {
		h = mw.Log(h)
	}
	log.Fatal(http.ListenAndServe(":8001", h))
}
