package main

import (
	"fmt"
	"log"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"

	"example.com/imap/fakemail"
)

func main() {
	addr := fakemail.Start(
		fakemail.Message("Bea <bea@example.com>", "Lunch on Friday?", "Are you free at noon?"),
		fakemail.Message("CI <ci@example.com>", "Build 881 passed", "All green."),
	)
	c, err := imapclient.DialInsecure(addr, nil)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	if err := c.Login(fakemail.User, fakemail.Password).Wait(); err != nil {
		log.Fatal(err)
	}
	if _, err := c.Select("INBOX", nil).Wait(); err != nil {
		log.Fatal(err)
	}

	flags := func(label string) {
		msgs, err := c.Fetch(imap.SeqSetNum(1, 2), &imap.FetchOptions{Flags: true}).Collect()
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-20s message 1 flags=%v  message 2 flags=%v\n", label, msgs[0].Flags, msgs[1].Flags)
	}

	read := func(num uint32, peek bool) {
		section := &imap.FetchItemBodySection{Peek: peek}
		_, err := c.Fetch(imap.SeqSetNum(num), &imap.FetchOptions{
			BodySection: []*imap.FetchItemBodySection{section},
		}).Collect()
		if err != nil {
			log.Fatal(err)
		}
	}

	flags("before reading:")
	read(1, false)
	read(2, true)
	flags("after reading both:")
}
