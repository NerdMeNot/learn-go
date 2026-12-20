package main

import (
	"fmt"
	"log"
	"net/http"
	"strings"

	"example.com/gotenbergdemo/gb"
	"example.com/gotenbergdemo/mkpdf"
)

func main() {
	// A stand-in for something only your network can reach: a "private"
	// service on loopback that hands out a PDF and counts who asked.
	hits := 0
	mux := http.NewServeMux()
	mux.HandleFunc("/internal.pdf", func(w http.ResponseWriter, r *http.Request) {
		hits++
		w.Write(mkpdf.Make("Internal use only"))
	})
	go func() { log.Fatal(http.ListenAndServe("127.0.0.1:4000", mux)) }()

	// downloadFrom: "fetch this URL for me, as if I had uploaded it".
	fields := map[string]string{"downloadFrom": `[{"url": "http://127.0.0.1:4000/internal.pdf"}]`}

	for _, server := range []struct{ name, url string }{
		{"as shipped", "http://localhost:3000"},
		{"with --api-download-from-deny-private-ips", "http://localhost:3001"},
	} {
		gb.BaseURL = server.url
		r, err := gb.Post("/forms/pdf/info", fields)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%s: %d %s\n", server.name, r.Status, strings.TrimSpace(string(r.Body)))
		fmt.Println("  times the private service was asked:", hits)
	}
}
