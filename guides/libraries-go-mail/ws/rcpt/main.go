package main

import (
	"errors"
	"fmt"
	"log"

	mail "github.com/wneessen/go-mail"

	"example.com/mailpage/fakesmtp"
)

func main() {
	srv := fakesmtp.New()
	srv.RejectRcpt = "typo@example.com"
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()
	c, err := mail.NewClient("127.0.0.1", mail.WithPort(srv.Port()), mail.WithTLSPolicy(mail.NoTLS))
	if err != nil {
		log.Fatal(err)
	}

	m := mail.NewMsg()
	if err := m.From("ada@example.com"); err != nil {
		log.Fatal(err)
	}
	// Two people who exist and one who doesn't.
	if err := m.To("grace@example.com", "typo@example.com", "linus@example.com"); err != nil {
		log.Fatal(err)
	}
	m.Subject("Meeting moved")
	m.SetBodyString(mail.TypeTextPlain, "We start at ten now.")

	err = c.DialAndSend(m)
	fmt.Println("error:", err)

	var sendErr *mail.SendError
	if errors.As(err, &sendErr) {
		fmt.Println("reason:", sendErr.Reason, "| code:", sendErr.ErrorCode(), "| temporary:", sendErr.IsTemp())
	}
	fmt.Println("delivered:", m.IsDelivered(), "| messages the server has:", len(srv.Messages()))

	// Drop the bad address and send the same message again.
	if err := m.To("grace@example.com", "linus@example.com"); err != nil {
		log.Fatal(err)
	}
	err = c.DialAndSend(m)
	fmt.Println("second try:", err, "| delivered:", m.IsDelivered(), "| messages the server has:", len(srv.Messages()))
}
