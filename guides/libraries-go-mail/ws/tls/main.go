package main

import (
	"fmt"
	"log"

	mail "github.com/wneessen/go-mail"

	"example.com/mailpage/fakesmtp"
)

func newMsg() *mail.Msg {
	m := mail.NewMsg()
	if err := m.From("ada@example.com"); err != nil {
		log.Fatal(err)
	}
	if err := m.To("grace@example.com"); err != nil {
		log.Fatal(err)
	}
	m.Subject("Hello")
	m.SetBodyString(mail.TypeTextPlain, "Hello from the dev server.")
	return m
}

func main() {
	// A local dev server, the kind you run to catch mail while you build.
	srv := fakesmtp.New()
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()

	c, err := mail.NewClient("127.0.0.1", mail.WithPort(srv.Port()))
	if err != nil {
		log.Fatal(err)
	}
	err = c.DialAndSend(newMsg())
	fmt.Println("default client: ", err)
	fmt.Println("server received:", len(srv.Messages()))

	c, err = mail.NewClient("127.0.0.1",
		mail.WithPort(srv.Port()),
		mail.WithTLSPolicy(mail.NoTLS),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = c.DialAndSend(newMsg())
	fmt.Println("with NoTLS:     ", err)
	fmt.Println("server received:", len(srv.Messages()))
}
