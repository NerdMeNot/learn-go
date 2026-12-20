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
		fakemail.Message("Billing <billing@example.com>", "Invoice 1042", "Please pay."),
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

	subject := func(set imap.NumSet) string {
		msgs, err := c.Fetch(set, &imap.FetchOptions{Envelope: true}).Collect()
		if err != nil {
			log.Fatal(err)
		}
		return msgs[0].Envelope.Subject
	}

	// The inbox as the user saw it: the invoice is number 2, with UID 2.
	fmt.Println("listing says number 2 is:", subject(imap.SeqSetNum(2)))

	// Meanwhile message 1 is deleted (by another client, a rule, or here).
	del := &imap.StoreFlags{Op: imap.StoreFlagsAdd, Silent: true, Flags: []imap.Flag{imap.FlagDeleted}}
	if err := c.Store(imap.SeqSetNum(1), del, nil).Close(); err != nil {
		log.Fatal(err)
	}
	if err := c.Expunge().Close(); err != nil {
		log.Fatal(err)
	}

	fmt.Println("later, number 2 is:      ", subject(imap.SeqSetNum(2)))
	fmt.Println("later, UID 2 is:         ", subject(imap.UIDSetNum(2)))
}
