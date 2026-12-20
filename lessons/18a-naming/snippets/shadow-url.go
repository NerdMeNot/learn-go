package main

import (
	"fmt"
	"net/url"
)

func main() {
	url, err := url.Parse("https://go.dev/doc/") // from here on, url is a *url.URL
	if err != nil {
		panic(err)
	}
	fmt.Println("page:", url)

	// Meant: parse the relative link "tutorial/" on its own, with the package.
	// Got: the method (*url.URL).Parse, which resolves it against url.
	link, err := url.Parse("tutorial/")
	fmt.Println("link:", link, err)
}
