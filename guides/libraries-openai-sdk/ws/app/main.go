package main

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"

	"github.com/openai/openai-go/v4"
	"github.com/openai/openai-go/v4/option"
	"github.com/openai/openai-go/v4/responses"

	"example.com/gptcalls/standin"
)

func main() {
	// A local server stands in for api.openai.com. There is no model behind it.
	srv := standin.New(func(w http.ResponseWriter, n int) {
		standin.Text(w, "Gophers dig because the tunnel is already half done.")
	})
	defer srv.Close()

	// With a real account this is just openai.NewClient(): it reads OPENAI_API_KEY.
	client := openai.NewClient(
		option.WithBaseURL(srv.BaseURL()),
		option.WithAPIKey("not-a-real-key"),
		option.WithUnsafeAllowHTTP(),
	)

	resp, err := client.Responses.New(context.Background(), responses.ResponseNewParams{
		Model:        openai.ChatModelGPT6_2Sol,
		Instructions: openai.String("Answer in one sentence."),
		Input:        responses.ResponseNewParamsInputUnion{OfString: openai.String("Why do gophers dig?")},
	})
	if err != nil {
		panic(err)
	}

	fmt.Println("status:", resp.Status)
	fmt.Println("text:  ", resp.OutputText())
	fmt.Println("tokens:", resp.Usage.InputTokens, "in,", resp.Usage.OutputTokens, "out")

	req := srv.Seen()[0]
	var pretty bytes.Buffer
	if err := json.Indent(&pretty, []byte(req.Body), "", "  "); err != nil {
		panic(err)
	}
	fmt.Println()
	fmt.Println("what the server saw:")
	fmt.Println(req.Method, req.Path)
	fmt.Println("Authorization:", req.Auth)
	fmt.Println(pretty.String())
}
