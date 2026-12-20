package main

import (
	"fmt"
	"log"
	"strings"

	"github.com/gocarina/gocsv"
)

// Text puts a single quote in front of a cell that starts with = + - or @.
// It is a start, not a full defence: OWASP's list of characters is longer.
type Text string

func (t Text) MarshalCSV() (string, error) {
	if t != "" && strings.ContainsRune("=+-@", rune(t[0])) {
		return "'" + string(t), nil
	}
	return string(t), nil
}

type Comment struct {
	Author string `csv:"author"`
	Text   string `csv:"text"`
}

type SafeComment struct {
	Author Text `csv:"author"`
	Text   Text `csv:"text"`
}

func main() {
	comments := []Comment{
		{Author: "Ada", Text: "Lovely product"},
		{Author: "Mallory", Text: "=1+1"},
	}
	out, err := gocsv.MarshalString(&comments)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print(out)

	safe := []SafeComment{
		{Author: "Ada", Text: "Lovely product"},
		{Author: "Mallory", Text: "=1+1"},
	}
	out, err = gocsv.MarshalString(&safe)
	if err != nil {
		log.Fatal(err)
	}
	fmt.Print("\n", out)
}
