// Command app is the web app, second version: a signup puts the email on a
// channel and answers at once; a goroutine sends the emails in the background.
package main

import (
	"context"
	"fmt"
	"log"
	"net/http"

	"example.com/welcome/mail"
)

func main() {
	log.SetFlags(0)
	mailer := mail.NewClient("http://localhost:4025")

	welcome := make(chan string, 1000)
	go func() {
		for email := range welcome {
			err := mailer.Send(context.Background(), mail.Message{To: email, Subject: "Welcome!"})
			if err != nil {
				log.Printf("welcome email to %s: %v", email, err)
				continue
			}
			log.Printf("sent welcome email to %s", email)
		}
	}()

	http.HandleFunc("POST /signup", func(w http.ResponseWriter, r *http.Request) {
		email := r.FormValue("email")
		welcome <- email
		w.WriteHeader(http.StatusAccepted)
		fmt.Fprintln(w, "welcome email queued for", email)
	})
	log.Print("app listening on localhost:8080")
	log.Fatal(http.ListenAndServe("localhost:8080", nil))
}
