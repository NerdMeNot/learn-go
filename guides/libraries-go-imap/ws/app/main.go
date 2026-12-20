package main

import (
	"bytes"
	"fmt"
	"io"
	"log"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-message/mail"

	"example.com/imap/fakemail"
)

var invoice = fakemail.Raw(`From: Billing <billing@example.com>
To: Alice <alice@example.com>
Subject: Invoice 1042
Date: Tue, 15 Dec 2026 10:30:00 +0000
MIME-Version: 1.0
Content-Type: multipart/mixed; boundary=XX

--XX
Content-Type: text/plain; charset=utf-8

Invoice attached. Thanks!
--XX
Content-Type: application/pdf
Content-Disposition: attachment; filename="invoice-1042.pdf"
Content-Transfer-Encoding: base64

JVBERi0xLjQK
--XX--
`)

func main() {
	addr := fakemail.Start(
		fakemail.Message("Bea <bea@example.com>", "Lunch on Friday?", "Are you free at noon?"),
		invoice,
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

	boxes, err := c.List("", "*", nil).Collect()
	if err != nil {
		log.Fatal(err)
	}
	for _, b := range boxes {
		fmt.Println("mailbox:", b.Mailbox)
	}

	box, err := c.Select("INBOX", nil).Wait()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("INBOX has", box.NumMessages, "messages")

	// Messages 1 to NumMessages: envelope, flags and UID, no bodies yet.
	var all imap.SeqSet
	all.AddRange(1, box.NumMessages)
	msgs, err := c.Fetch(all, &imap.FetchOptions{UID: true, Flags: true, Envelope: true}).Collect()
	if err != nil {
		log.Fatal(err)
	}
	for _, m := range msgs {
		fmt.Printf("%d  uid=%d  %-18s from %s  flags=%v\n",
			m.SeqNum, m.UID, m.Envelope.Subject, m.Envelope.From[0].Addr(), m.Flags)
	}

	// Read the second message. Peek leaves it unread (see "Where it bites").
	section := &imap.FetchItemBodySection{Peek: true}
	got, err := c.Fetch(imap.SeqSetNum(2), &imap.FetchOptions{
		BodySection: []*imap.FetchItemBodySection{section},
	}).Collect()
	if err != nil {
		log.Fatal(err)
	}
	mr, err := mail.CreateReader(bytes.NewReader(got[0].FindBodySection(section)))
	if err != nil {
		log.Fatal(err)
	}
	for {
		p, err := mr.NextPart()
		if err == io.EOF {
			break
		} else if err != nil {
			log.Fatal(err)
		}
		switch h := p.Header.(type) {
		case *mail.InlineHeader:
			text, _ := io.ReadAll(p.Body)
			fmt.Printf("text: %q\n", text)
		case *mail.AttachmentHeader:
			name, _ := h.Filename()
			fmt.Println("attachment:", name)
		}
	}

	unseen, err := c.Search(&imap.SearchCriteria{NotFlag: []imap.Flag{imap.FlagSeen}}, nil).Wait()
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println("unread (sequence numbers):", unseen.AllSeqNums())

	if err := c.Logout().Wait(); err != nil {
		log.Fatal(err)
	}
}
