package main

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"

	"github.com/resend/resend-go/v4"
)

func main() {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		body, _ := io.ReadAll(r.Body)
		fmt.Println("request body:", len(body), "bytes")
		if i := bytes.Index(body, []byte(`"content":`)); i >= 0 {
			fmt.Printf("  %s...\n", body[i:i+60])
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"id":"stand-in-0001"}`)
	}))
	defer srv.Close()

	client := resend.NewClient("re_stand_in_key")
	client.BaseURL, _ = url.Parse(srv.URL + "/")

	file := bytes.Repeat([]byte("hello"), 200) // 1,000 bytes
	fmt.Println("attachment:", len(file), "bytes")
	_, err := client.Emails.Send(&resend.SendEmailRequest{
		From:    "Acme <hello@acme.example>",
		To:      []string{"ada@example.com"},
		Subject: "Your file",
		Text:    "Attached.",
		Attachments: []*resend.Attachment{
			{Filename: "hello.txt", Content: file},
		},
	})
	if err != nil {
		fmt.Println("send failed:", err)
	}
}
