// Package fakemail starts the in-memory IMAP server that ships with go-imap
// (imapserver/imapmemserver) on a random local port, with one user and some
// messages in the INBOX. It is a stand-in for a real mail server, so that
// every program on the page has something to read.
package fakemail

import (
	"log"
	"net"
	"strings"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

const (
	User     = "alice"
	Password = "not-a-real-password"
)

// Raw turns a message written with \n line endings into one with \r\n,
// which is what IMAP and email use.
func Raw(s string) string {
	return strings.ReplaceAll(s, "\n", "\r\n")
}

// Message builds a small plain-text message.
func Message(from, subject, body string) string {
	return Raw("From: " + from + "\n" +
		"To: Alice <alice@example.com>\n" +
		"Subject: " + subject + "\n" +
		"Date: Mon, 14 Dec 2026 09:00:00 +0000\n" +
		"Content-Type: text/plain; charset=utf-8\n" +
		"\n" +
		body + "\n")
}

// Start runs the server and puts the messages in alice's INBOX, oldest
// first. It returns the address to dial.
func Start(inbox ...string) string {
	mem := imapmemserver.New()
	user := imapmemserver.NewUser(User, Password)
	for _, name := range []string{"INBOX", "Archive"} {
		if err := user.Create(name, nil); err != nil {
			log.Fatal(err)
		}
	}
	mem.AddUser(user)

	server := imapserver.New(&imapserver.Options{
		NewSession: func(*imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
			return mem.NewSession(), nil, nil
		},
		Caps:         imap.CapSet{imap.CapIMAP4rev1: {}, imap.CapIMAP4rev2: {}},
		InsecureAuth: true, // no TLS on localhost
	})
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		log.Fatal(err)
	}
	go server.Serve(ln)

	c, err := imapclient.DialInsecure(ln.Addr().String(), nil)
	if err != nil {
		log.Fatal(err)
	}
	defer c.Close()
	if err := c.Login(User, Password).Wait(); err != nil {
		log.Fatal(err)
	}
	for _, m := range inbox {
		cmd := c.Append("INBOX", int64(len(m)), nil)
		if _, err := cmd.Write([]byte(m)); err != nil {
			log.Fatal(err)
		}
		if err := cmd.Close(); err != nil {
			log.Fatal(err)
		}
		if _, err := cmd.Wait(); err != nil {
			log.Fatal(err)
		}
	}
	if err := c.Logout().Wait(); err != nil {
		log.Fatal(err)
	}
	return ln.Addr().String()
}
