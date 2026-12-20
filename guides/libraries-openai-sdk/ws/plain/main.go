package main

import (
	"context"
	"fmt"
	"net/http"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"

	"example.com/gptcalls/standin"
)

func ask(client openai.Client) error {
	_, err := client.Responses.New(context.Background(), responses.ResponseNewParams{
		Model: openai.ChatModelGPT6_2Sol,
		Input: responses.ResponseNewParamsInputUnion{OfString: openai.String("Hello")},
	})
	return err
}

func main() {
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Text(w, "Hello!")
	})
	defer srv.Close()

	// 1. The stand-in is on this machine, over plain http, and we say nothing about it.
	err := ask(openai.NewClient(
		option.WithBaseURL(srv.BaseURL()),
		option.WithAPIKey("not-a-real-key"),
	))
	fmt.Println("1. loopback, no opt-in:   ", err, "| requests seen:", srv.Count())

	// 2. Same server, with the opt-in.
	err = ask(openai.NewClient(
		option.WithBaseURL(srv.BaseURL()),
		option.WithAPIKey("not-a-real-key"),
		option.WithUnsafeAllowHTTP(),
	))
	fmt.Println("2. loopback, with opt-in: ", err, "| requests seen:", srv.Count())

	// 3. A server somewhere else on the network, with the opt-in.
	err = ask(openai.NewClient(
		option.WithBaseURL("http://192.168.1.50:8080/v1"),
		option.WithAPIKey("not-a-real-key"),
		option.WithUnsafeAllowHTTP(),
	))
	fmt.Println("3. LAN address, opt-in:   ", err)
}
