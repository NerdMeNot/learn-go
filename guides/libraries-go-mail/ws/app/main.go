package main

import (
	"fmt"
	"log"
	"strings"

	mail "github.com/wneessen/go-mail"

	"example.com/mailpage/fakesmtp"
)

func main() {
	// A stand-in for a real mail server, so this runs anywhere.
	srv := fakesmtp.New()
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()

	m := mail.NewMsg()
	if err := m.From("Ada <ada@example.com>"); err != nil {
		log.Fatal(err)
	}
	if err := m.To("grace@example.com"); err != nil {
		log.Fatal(err)
	}
	if err := m.Cc("hopper@example.com"); err != nil {
		log.Fatal(err)
	}
	if err := m.Bcc("boss@example.com"); err != nil {
		log.Fatal(err)
	}
	m.Subject("Your invoice")
	m.SetBodyString(mail.TypeTextPlain, "Hi Grace, the invoice is attached.")
	m.AddAlternativeString(mail.TypeTextHTML, "<p>Hi Grace, the invoice is <b>attached</b>.</p>")
	if err := m.AttachReader("invoice.txt", strings.NewReader("Total: 42.00\n")); err != nil {
		log.Fatal(err)
	}

	// A real server would be smtp.example.com on port 587 with a username and
	// password. The stand-in is on localhost and has no TLS, so we say so.
	c, err := mail.NewClient("127.0.0.1",
		mail.WithPort(srv.Port()),
		mail.WithTLSPolicy(mail.NoTLS),
	)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.DialAndSend(m); err != nil {
		log.Fatal(err)
	}
	fmt.Println("delivered:", m.IsDelivered())

	got := srv.Messages()[0]
	header, err := got.Header()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("envelope from:", got.From)
	fmt.Println("envelope to:  ", strings.Join(got.To, ", "))
	for _, name := range []string{"From", "To", "Cc", "Bcc", "Subject"} {
		fmt.Printf("header %-8s %q\n", name+":", header.Get(name))
	}
	for _, part := range got.Parts() {
		fmt.Println("part:", part)
	}
}
