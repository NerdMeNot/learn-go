package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"example.com/claudecalls/standin"
)

func ask(name string, handle func(w http.ResponseWriter, n int), opts ...option.RequestOption) {
	srv := standin.New(handle)
	defer srv.Close()

	opts = append(opts, option.WithBaseURL(srv.URL), option.WithAPIKey("stand-in-key"))
	client := anthropic.NewClient(opts...)

	start := time.Now()
	_, err := client.Messages.New(context.Background(), anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: 100,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("hi"))},
	})

	fmt.Println(name)
	fmt.Printf("  server saw %d request(s)\n", srv.Count())
	var apierr *anthropic.Error
	switch {
	case err == nil:
		fmt.Println("  your code got: a message, no error")
	case errors.As(err, &apierr):
		fmt.Printf("  your code got: status %d, request id %s\n", apierr.StatusCode, apierr.RequestID)
	default:
		fmt.Println("  your code got:", err)
	}
	if time.Since(start) >= time.Second {
		fmt.Println("  the call took a second or more")
	}
	fmt.Println()
}

func main() {
	overloaded := func(w http.ResponseWriter, n int) {
		if n < 3 {
			standin.Error(w, 529, "overloaded_error", "Overloaded")
			return
		}
		standin.Message(w, `[{"type":"text","text":"hello"}]`)
	}
	ask("two 529s, then a good answer", overloaded)

	ask("a 400 (a mistake in the request)", func(w http.ResponseWriter, n int) {
		standin.Error(w, 400, "invalid_request_error", "messages: at least one message is required")
	})

	broken := func(w http.ResponseWriter, n int) {
		standin.Error(w, 500, "api_error", "Internal server error")
	}
	ask("a 500 every time", broken)
	ask("a 500 every time, WithMaxRetries(0)", broken, option.WithMaxRetries(0))

	ask("a 429 that says retry-after: 1", func(w http.ResponseWriter, n int) {
		if n == 1 {
			standin.Error(w, 429, "rate_limit_error", "Rate limited", "retry-after", "1")
			return
		}
		standin.Message(w, `[{"type":"text","text":"hello"}]`)
	})
}
