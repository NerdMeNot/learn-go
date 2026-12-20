package main

import (
	"fmt"
	"log"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"example.com/imap/fakemail"
)

func main() {
	addr := fakemail.Start(
		fakemail.Message("Bea <bea@example.com>", "Lunch on Friday?", "Are you free at noon?"),
	)
	c, err := imapclient.DialInsecure(addr, nil)
	if err != nil {
		log.Fatal(err)
	}
	if err := c.Login(fakemail.User, fakemail.Password).Wait(); err != nil {
		log.Fatal(err)
	}
	if _, err := c.Select("INBOX", nil).Wait(); err != nil {
		log.Fatal(err)
	}

	// Ask for a body, then never read it and never call Close.
	section := &imap.FetchItemBodySection{Peek: true}
	c.Fetch(imap.SeqSetNum(1), &imap.FetchOptions{
		BodySection: []*imap.FetchItemBodySection{section},
	})

	done := make(chan error, 1)
	go func() { done <- c.Noop().Wait() }()

	select {
	case err := <-done:
		fmt.Println("NOOP finished, error:", err)
	case <-time.After(3 * time.Second):
		fmt.Println("NOOP still waiting after 3 seconds")
	}

	// Closing the connection should at least get us out.
	closed := make(chan error, 1)
	go func() { closed <- c.Close() }()

	select {
	case err := <-closed:
		fmt.Println("Close finished, error:", err)
	case <-time.After(3 * time.Second):
		fmt.Println("Close still waiting after 3 seconds")
	}
}
