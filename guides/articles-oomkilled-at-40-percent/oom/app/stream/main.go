// The contacts service, reading the file one row at a time.
package main

import (
	"bufio"
	"contacts/list"
	"fmt"
	"log"
	"net"
	"net/http"
	"strings"
)

var unsubscribed map[string]bool

func importContacts(w http.ResponseWriter, r *http.Request) {
	log.Print("import started")
	defer log.Print("import finished")

	ok := 0
	rows := bufio.NewScanner(r.Body)
	for rows.Scan() {
		fields := strings.Split(rows.Text(), ",")
		if len(fields) < 4 {
			continue
		}
		email := strings.ToLower(fields[1])
		if !unsubscribed[email] {
			ok++
		}
	}
	if err := rows.Err(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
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
