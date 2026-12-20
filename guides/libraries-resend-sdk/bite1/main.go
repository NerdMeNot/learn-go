package main

import (
	"context"
	"fmt"
	"time"

	"github.com/resendlabs/resend-go"
)

func main() {
	client := resend.NewClient("re_stand_in_key")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	sent, err := client.Emails.SendWithContext(ctx, &resend.SendEmailRequest{
		From:    "Acme <hello@acme.example>",
		To:      []string{"ada@example.com"},
		Subject: "Welcome to Acme",
		Text:    "Glad you're here.",
	})
	if err != nil {
		fmt.Println("send failed:", err)
		return
	}
	fmt.Println("sent, id:", sent.Id)
}
