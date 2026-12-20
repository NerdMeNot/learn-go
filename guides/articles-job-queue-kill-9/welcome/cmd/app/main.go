// Command app is the web app. A signup saves the user and queues the welcome
// email in one transaction, and answers without waiting for the mail server.
package main

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"net/http"

	"example.com/welcome/queue"
)

func main() {
	log.SetFlags(0)
	db, err := queue.Open("jobs.db")
	if err != nil {
		log.Fatal(err)
	}
	if err := queue.Create(context.Background(), db); err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("POST /signup", signup(db))
	log.Print("app listening on localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}

func signup(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		if err := queue.Signup(r.Context(), db, email); err != nil {
			log.Printf("signup %s: %v", email, err)
			http.Error(w, "could not sign you up", http.StatusInternalServerError)
			return
		}
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprintln(w, "welcome email queued for", email)
	}
}
