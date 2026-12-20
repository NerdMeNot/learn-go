package main

import (
	"context"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/brianvoe/gofakeit/v7"
)

func main() {
	faker := gofakeit.New(1)
	var r net.Resolver
	withMail := 0
	const n = 20
	for range n {
		email := faker.Email()
		domain := email[strings.Index(email, "@")+1:]

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		mx, err := r.LookupMX(ctx, domain)
		cancel()

		note := "no mail server"
		if err == nil && len(mx) > 0 {
			withMail++
			note = "accepts mail"
		}
		fmt.Printf("%-40s %s\n", email, note)
	}
	fmt.Printf("%d of %d domains publish a mail server\n", withMail, n)
}
