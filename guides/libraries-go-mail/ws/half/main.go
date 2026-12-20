package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"

	mail "github.com/wneessen/go-mail"

	"example.com/mailpage/fakesmtp"
)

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

	m := mail.NewMsg()
	if err := m.From("ada@example.com"); err != nil {
		log.Fatal(err)
	}
	if err := m.To("grace@example.com"); err != nil {
		log.Fatal(err)
	}
	m.Subject("The report")
	m.SetBodyString(mail.TypeTextPlain, "The report is attached.")
	m.AttachFile(report) // the file is there, so this is fine

	// Something tidies up the temp folder before the send. It happens.
	if err := os.Remove(report); err != nil {
		log.Fatal(err)
	}

	err = c.DialAndSend(m)
	fmt.Println("DialAndSend returned:")
	for _, line := range strings.Split(err.Error(), "\n") {
		// Leave out the random Message-ID and temp folder name, so the output is the same every run.
		line, _, _ = strings.Cut(line, ", affected message ID")
		fmt.Println("  " + strings.ReplaceAll(line, dir, "<temp dir>"))
	}
	fmt.Println("m.IsDelivered():", m.IsDelivered())

	fmt.Println("messages the server has:", len(srv.Messages()))
	got := srv.Messages()[0]
	fmt.Println("parts it has:", got.Parts())
	lines := strings.Split(strings.TrimSpace(strings.ReplaceAll(got.Raw, "\r\n", "\n")), "\n")
	fmt.Println("last line of what it was sent:", lines[len(lines)-1])
}
