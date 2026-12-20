package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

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
	m.Subject("The report")
	m.SetBodyString(mail.TypeTextPlain, "The report is attached.")
	return m
}

func main() {
	srv := fakesmtp.New()
	if err := srv.Start(); err != nil {
		log.Fatal(err)
	}
	defer srv.Close()
	c, err := mail.NewClient("127.0.0.1", mail.WithPort(srv.Port()), mail.WithTLSPolicy(mail.NoTLS))
	if err != nil {
		log.Fatal(err)
	}

	dir, err := os.MkdirTemp("", "report")
	if err != nil {
		log.Fatal(err)
	}
	defer os.RemoveAll(dir)
	report := filepath.Join(dir, "report.txt")
	if err := os.WriteFile(report, []byte("Q4 numbers\n"), 0o644); err != nil {
		log.Fatal(err)
	}

	// 1. A typo in the file name.
	m := newMsg()
	m.AttachFile(filepath.Join(dir, "reprot.txt"))
	err = c.DialAndSend(m)
	fmt.Println("1. typo, send error:", err)
	fmt.Println("   attachments on the message:", len(m.GetAttachments()))
	fmt.Println("   parts the server got:", srv.Messages()[0].Parts())

	// 2. The right name.
	m = newMsg()
	m.AttachFile(report)
	err = c.DialAndSend(m)
	fmt.Println("2. right name, send error:", err)
	fmt.Println("   parts the server got:", srv.Messages()[1].Parts())

	// 3. A function that returns an error for the typo.
	m = newMsg()
	err = m.AttachFromIOFS("reprot.txt", os.DirFS(dir))
	fmt.Println("3. AttachFromIOFS with the typo:", err)
}
