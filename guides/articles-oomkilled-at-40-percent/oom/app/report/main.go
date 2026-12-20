// The contacts service, reading one row at a time, and telling people which rows were wrong.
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

	ok, line := 0, 0
	var problems []string
	rows := bufio.NewScanner(r.Body)
	for rows.Scan() {
		line++
		fields := strings.Split(rows.Text(), ",")
		if len(fields) < 4 {
			problems = append(problems, fmt.Sprintf("line %d: expected 4 columns, found %d", line, len(fields)))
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
	// show them the first three
	for _, p := range problems[:min(3, len(problems))] {
		fmt.Fprintln(w, "  "+p)
	}
	if len(problems) > 3 {
		fmt.Fprintf(w, "  and %d more\n", len(problems)-3)
	}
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
