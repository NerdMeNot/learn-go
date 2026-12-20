package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/anthropics/anthropic-sdk-go/v2"
	"github.com/anthropics/anthropic-sdk-go/v2/option"

	"example.com/claudecalls/standin"
)

func params(maxTokens int64) anthropic.MessageNewParams {
	return anthropic.MessageNewParams{
		Model:     anthropic.ModelClaudeSonnet5_5,
		MaxTokens: maxTokens,
		Messages:  []anthropic.MessageParam{anthropic.NewUserMessage(anthropic.NewTextBlock("hi"))},
	}
}

func main() {
	var srv *standin.Server
	report := func(what string, err error) {
		fmt.Printf("%-34s err = %v (requests sent so far: %d)\n", what, err, srv.Count())
	}

	srv = standin.New(func(w http.ResponseWriter, n int) {
		standin.Message(w, `[{"type":"text","text":"ok"}]`)
	})
	defer srv.Close()

	client := anthropic.NewClient(option.WithBaseURL(srv.URL), option.WithAPIKey("stand-in-key"))
	ctx := context.Background()

	for _, max := range []int64{21333, 21334, 64000} {
		_, err := client.Messages.New(ctx, params(max))
		report(fmt.Sprintf("New, MaxTokens %d", max), err)
	}

	_, err := client.Messages.New(ctx, params(64000), option.WithRequestTimeout(30*time.Minute))
	report("New, 64000 and a timeout set", err)

	stream := client.Messages.NewStreaming(ctx, params(64000))
	for stream.Next() {
	}
	report("NewStreaming, MaxTokens 64000", stream.Err())
}
