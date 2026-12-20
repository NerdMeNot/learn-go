// A stand-in for an email provider, and for an analytics dashboard. It sends nothing.
// It counts what it's asked to do, and GET /stats tells you.
package main

import (
	"flag"
	"fmt"
	"log"
	"net"
	"net/http"
	"sync"
	"time"
)

func main() {
	delay := flag.Duration("delay", 0, "how long each email takes to send")
	flag.Parse()

	var mu sync.Mutex
	var delivered, dashboard, now, most int
	people := map[string]bool{}

	http.HandleFunc("POST /send", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		now++
		most = max(most, now)
		mu.Unlock()

		time.Sleep(*delay)

		mu.Lock()
		now--
		delivered++
		people[r.FormValue("email")] = true
		mu.Unlock()
	})
	http.HandleFunc("POST /count", func(w http.ResponseWriter, r *http.Request) {
		time.Sleep(*delay)
		mu.Lock()
		dashboard++
		mu.Unlock()
	})
	http.HandleFunc("GET /stats", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		fmt.Fprintf(w, "emails delivered: %d\n", delivered)
		fmt.Fprintf(w, "different people emailed: %d\n", len(people))
		fmt.Fprintf(w, "most emails going out at once: %d\n", most)
		if dashboard > 0 {
			fmt.Fprintf(w, "signups on the dashboard: %d\n", dashboard)
		}
	})
	http.HandleFunc("POST /reset", func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		delivered, dashboard, most = 0, 0, 0
		clear(people)
	})

	ln, err := net.Listen("tcp", "localhost:4025")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("email provider listening on :4025")
	log.Fatal(http.Serve(ln, nil))
}
