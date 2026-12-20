package main

import (
	"errors"
	"fmt"
	"time"
)

type Status int

func (s Status) String() string { return [...]string{"off", "on"}[s] }

// Cases are tried in order and the first match wins. A value can match
// several interface cases, so put the more specific ones first.
func label(v any) string {
	switch x := v.(type) {
	case error:
		return "error: " + x.Error()
	case fmt.Stringer:
		return "stringer: " + x.String()
	default:
		return fmt.Sprint("other: ", x)
	}
}

func main() {
	fmt.Println(label(Status(1)))
	fmt.Println(label(2 * time.Second)) // time.Duration has a String method
	fmt.Println(label(errors.New("disk full")))
	fmt.Println(label(3))
}
