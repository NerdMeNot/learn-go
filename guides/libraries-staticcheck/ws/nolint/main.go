package main

import (
	"fmt"
	"strings"
)

func shout(s string) string {
	//nolint:staticcheck // Title is fine for ASCII names
	return strings.Title(s) + "!"
}

func whisper(s string) string {
	//lint:ignore SA1019 Title is fine for ASCII names
	return strings.Title(s) + "..."
}

func plain(s string) string {
	//lint:ignore SA1019 this used to call strings.Title
	return strings.ToUpper(s)
}

func main() {
	fmt.Println(shout("hello"), whisper("hello"), plain("hello"))
}
