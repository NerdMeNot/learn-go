package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"

	"github.com/resend/resend-go/v4"
)

func main() {
	// A stand-in for api.resend.com that prints what it receives.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Println("stand-in received:", r.Method, r.URL.Path)
		fmt.Println("  Authorization:", r.Header.Get("Authorization"))
		fmt.Println("  Content-Type: ", r.Header.Get("Content-Type"))
		fmt.Println("  User-Agent:   ", r.Header.Get("User-Agent"))
		fmt.Println("  body:         ", strings.TrimSpace(string(body)))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"id": "stand-in-0001"})
	}))
	defer srv.Close()

	client := resend.NewClient("re_stand_in_key")
	base, err := url.Parse(srv.URL + "/")
	if err != nil {
		panic(err)
	}
	client.BaseURL = base

	sent, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    "Acme <hello@acme.example>",
		To:      []string{"ada@example.com"},
		Subject: "Welcome to Acme",
		Html:    "<p>Glad you're here.</p>",
		Tags:    []resend.Tag{{Name: "category", Value: "welcome"}},
	})
	if err != nil {
		fmt.Println("send failed:", err)
		return
	}
	fmt.Println("sent, id:", sent.Id)
}
