package main

import (
	"golang.org/x/text/language"
	"golang.org/x/text/message"
)

func main() {
	message.NewPrinter(language.German).Printf("hello %d\n", 1234567)
}
