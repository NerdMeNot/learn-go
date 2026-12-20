package main

import (
	"fmt"
	"log"

	mail "github.com/wneessen/go-mail"

	"example.com/mailpage/fakesmtp"
)

func newMsg(to string) *mail.Msg {
	m := mail.NewMsg()
	if err := m.From("ada@example.com"); err != nil {
		log.Fatal(err)
	}
	if err := m.To(to); err != nil {
		log.Fatal(err)
	}
	m.Subject("Team lunch on Friday")
	m.SetBodyString(mail.TypeTextPlain, "Noon, the usual place.")
	return m
}

// report prints each message's Message-ID as a label (A, B, ...) in order of first
// appearance, so equal IDs get equal letters.
func report(srv *fakesmtp.Server, from int) {
	seen := map[string]string{}
	for _, got := range srv.Messages()[from:] {
		header, err := got.Header()
		if err != nil {
			log.Fatal(err)
		}
		id := header.Get("Message-ID")
		if _, ok := seen[id]; !ok {
			seen[id] = string(rune('A' + len(seen)))
		}
		fmt.Printf("  to %-18s Message-ID %s\n", got.To[0], seen[id])
	}
}

func main() {
	srv := fakesmtp.New()
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()
	c, err := mail.NewClient("127.0.0.1", mail.WithPort(srv.Port()), mail.WithTLSPolicy(mail.NoTLS))
	if err != nil {
		log.Fatal(err)
	}
	people := []string{"alice@example.com", "bob@example.com", "carol@example.com"}

	fmt.Println("one Msg, changing To each time:")
	m := newMsg(people[0])
	for _, p := range people {
		if err := m.To(p); err != nil {
			log.Fatal(err)
		}
		if err := c.DialAndSend(m); err != nil {
			log.Fatal(err)
		}
	}
	report(srv, 0)

	fmt.Println("a new Msg each time:")
	start := len(srv.Messages())
	for _, p := range people {
		if err := c.DialAndSend(newMsg(p)); err != nil {
			log.Fatal(err)
		}
	}
	report(srv, start)
}
