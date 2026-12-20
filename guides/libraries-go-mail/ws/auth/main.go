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
	m.SetBodyString(mail.TypeTextPlain, "Hello.")
	return m
}

func main() {
	// This server, like most real ones, only takes mail from people who logged in.
	srv := fakesmtp.New()
	srv.RequireAuth = true
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()

	c, err := mail.NewClient("127.0.0.1",
		mail.WithPort(srv.Port()),
		mail.WithTLSPolicy(mail.NoTLS),
		mail.WithUsername("ada"),
		mail.WithPassword("hunter2"),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = c.DialAndSend(newMsg())
	fmt.Println("username and password only:", err)

	c, err = mail.NewClient("127.0.0.1",
		mail.WithPort(srv.Port()),
		mail.WithTLSPolicy(mail.NoTLS),
		mail.WithSMTPAuth(mail.SMTPAuthPlain),
		mail.WithUsername("ada"),
		mail.WithPassword("hunter2"),
	)
	if err != nil {
		log.Fatal(err)
	}
	err = c.DialAndSend(newMsg())
	fmt.Println("with WithSMTPAuth:         ", err)
	fmt.Println("delivered, and logged in:  ", len(srv.Messages()) == 1 && srv.Messages()[0].Authed)
}
