// signup plays the part of a person filling in the signup form.
//
//	signup you@example.com   sign up once
//	signup -n 15             sign up 15 different people, one after another
package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"time"
)

var client = &http.Client{Timeout: 2 * time.Second}

func signup(email string) string {
	resp, err := client.PostForm("http://localhost:8080/signup", url.Values{"email": {email}})
	var ne net.Error
	switch {
	case errors.As(err, &ne) && ne.Timeout():
		return "... (spinning. gave up after 2 seconds)"
	case err != nil:
		return "no answer. the connection was cut."
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	return fmt.Sprintf("%d  %s", resp.StatusCode, body)
}

func main() {
	n := flag.Int("n", 0, "sign up this many people")
	flag.Parse()
	for i := 1; i <= *n; i++ {
		email := fmt.Sprintf("person%02d@example.com", i)
		fmt.Printf("%s  %s\n", email, signup(email))
	}
	for _, email := range flag.Args() {
		fmt.Println(signup(email))
	}
}
