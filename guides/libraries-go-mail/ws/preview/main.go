package main

import (
	"bytes"
	"fmt"
	"log"
	"strings"
	"time"

	mail "github.com/wneessen/go-mail"
)

func main() {
	m := mail.NewMsg(mail.WithNoDefaultUserAgent())
	if err := m.From("ada@example.com"); err != nil {
		log.Fatal(err)
	}
	if err := m.To("grace@example.com"); err != nil {
		log.Fatal(err)
	}
	m.Subject("Crème brûlée at 4?")
	m.SetBodyString(mail.TypeTextPlain, "Bring spoons.")

	// Normally go-mail makes these two up when it sends. Fixed here so the
	// output is the same every time.
	m.SetMessageIDWithValue("demo-1@example.com")
	m.SetDateWithValue(time.Date(2026, 12, 18, 9, 0, 0, 0, time.UTC))

	// A Msg can write itself anywhere, with no server involved. Email ends its
	// lines with \r\n; we swap that for \n so the lines show up one per row.
	var buf bytes.Buffer
	if _, err := m.WriteTo(&buf); err != nil {
		log.Fatal(err)
	}
	fmt.Println(strings.ReplaceAll(buf.String(), "\r\n", "\n"))
	fmt.Println("---")
	fmt.Println("encoding:", m.Encoding(), "| charset:", m.Charset())
}
