// Command app is the web app, first version: a signup sends the welcome email
// before it answers.
package main

import (
	"fmt"
	"log"
	"net/http"

	"example.com/welcome/mail"
)

func main() {
	log.SetFlags(0)
	mailer := mail.NewClient("http://localhost:4025")
	http.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		// (Saving the user is left out: this version is about the email.)
		err := mailer.Send(r.Context(), mail.Message{To: email, Subject: "Welcome!"})
		if err != nil {
			http.Error(w, "could not send your welcome email", http.StatusBadGateway)
			return
		}
		fmt.Fprintln(w, "welcome,", email)
	})
	log.Print("app listening on localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
