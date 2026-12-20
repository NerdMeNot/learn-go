// The contacts service. You send it a CSV file of contacts and it tells you how many
// of them you're allowed to email.
package main

import (
	"bytes"
	"contacts/list"
	"fmt"
	"io"
	"log"
	"net"
	"net/http"
	"strings"
)

var unsubscribed map[string]bool

func importContacts(w http.ResponseWriter, r *http.Request) {
	log.Print("import started")
	defer log.Print("import finished")

	data, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	ok := 0
	for _, row := range bytes.Split(data, []byte("\n")) {
		fields := strings.Split(string(row), ",")
		if len(fields) < 4 {
			continue
		}
		email := strings.ToLower(fields[1])
		if !unsubscribed[email] {
			ok++
		}
	}
	fmt.Fprintf(w, "%d contacts imported\n", ok)
}

func main() {
	log.SetFlags(0)
	unsubscribed = list.Load()

	ln, err := net.Listen("tcp", "127.0.0.1:8080")
	if err != nil {
		log.Fatal(err)
	}
	http.HandleFunc("POST /import", importContacts)
	log.Fatal(http.Serve(ln, nil))
}
